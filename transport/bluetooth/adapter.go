package bluetooth

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/anibaldeboni/go-niimbot/transport"

	"github.com/anibaldeboni/go-niimbot/protocol"

	"github.com/anibaldeboni/go-niimbot/internal/btenable"

	clientpkg "github.com/anibaldeboni/go-niimbot/client"

	uuid "github.com/google/uuid"

	tinybt "tinygo.org/x/bluetooth"
)

const defaultTransceiveTimeout = 3 * time.Second

type Dialer struct {
	adapter *tinybt.Adapter
}

type writeCharacteristic interface {
	WriteWithoutResponse([]byte) (int, error)
	Write([]byte) (int, error)
}

type packetAssembler struct {
	buf []byte
}

type scanCandidate struct {
	address tinybt.Address
	value   string
}

type Connection struct {
	device            tinybt.Device
	writers           []writeCharacteristic
	incoming          chan protocol.Packet
	transceiveTimeout time.Duration
	preferredWriter   int
	mu                sync.Mutex
	closeOnce         sync.Once
	assembler         packetAssembler
}

func NewDialer() *Dialer {
	return &Dialer{adapter: tinybt.DefaultAdapter}
}

func validateAddress(address transport.Address) error {
	switch address.Kind {
	case transport.AddressKindMAC:
		if _, err := tinybt.ParseMAC(address.Value); err != nil {
			return fmt.Errorf("%w: invalid MAC address %q", clientpkg.ErrValidation, address.Value)
		}
		return nil
	case transport.AddressKindUUID:
		parsed, err := uuid.Parse(address.Value)
		if err != nil || parsed.String() != address.Value {
			return fmt.Errorf("%w: invalid canonical UUID %q", clientpkg.ErrValidation, address.Value)
		}
		return nil
	default:
		return fmt.Errorf("%w: unsupported address kind %q", clientpkg.ErrValidation, address.Kind)
	}
}

func classifyConnectError(op string, err error) error {
	if err == nil {
		return nil
	}
	return &clientpkg.OpError{Kind: clientpkg.ErrConnect, Op: op, Err: err}
}

func (d *Dialer) Dial(ctx context.Context, address transport.Address, cfg transport.Config) (transport.Connection, error) {
	if err := validateAddress(address); err != nil {
		return nil, err
	}
	if d == nil || d.adapter == nil {
		return nil, classifyConnectError("dial", fmt.Errorf("bluetooth adapter is not configured"))
	}
	if err := btenable.Enable(d.adapter); err != nil {
		return nil, classifyConnectError("enable_adapter", err)
	}

	target, err := scanForAddress(ctx, address, func(cb func(scanCandidate)) error {
		return d.adapter.Scan(func(_ *tinybt.Adapter, result tinybt.ScanResult) {
			cb(scanCandidate{address: result.Address, value: result.Address.String()})
		})
	}, d.adapter.StopScan)
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, &clientpkg.OpError{Kind: clientpkg.ErrTimeout, Op: "scan", Err: err}
		}
		return nil, classifyConnectError("scan", err)
	}

	device, err := d.adapter.Connect(target, tinybt.ConnectionParams{ConnectionTimeout: tinybt.NewDuration(cfg.ConnectTimeout)})
	if err != nil {
		return nil, classifyConnectError("connect", err)
	}

	services, err := device.DiscoverServices(nil)
	if err != nil {
		_ = device.Disconnect()
		return nil, &clientpkg.OpError{Kind: clientpkg.ErrProtocol, Op: "discover_services", Err: err}
	}

	conn := &Connection{
		device:            device,
		incoming:          make(chan protocol.Packet, 32),
		transceiveTimeout: cfg.TransceiveTimeout,
		preferredWriter:   -1,
	}
	if conn.transceiveTimeout <= 0 {
		conn.transceiveTimeout = defaultTransceiveTimeout
	}

	notifyingWriters := make([]writeCharacteristic, 0)
	fallbackWriters := make([]writeCharacteristic, 0)

	for _, service := range services {
		chars, err := service.DiscoverCharacteristics(nil)
		if err != nil {
			_ = device.Disconnect()
			return nil, &clientpkg.OpError{Kind: clientpkg.ErrProtocol, Op: "discover_characteristics", Err: err}
		}
		for i := range chars {
			characteristic := chars[i]
			writer := writeCharacteristic(characteristic)
			if err := (&characteristic).EnableNotifications(func(buf []byte) {
				conn.handleNotification(buf)
			}); err == nil {
				notifyingWriters = append(notifyingWriters, writer)
				continue
			}
			fallbackWriters = append(fallbackWriters, writer)
		}
	}

	conn.writers = append(conn.writers, notifyingWriters...)
	conn.writers = append(conn.writers, fallbackWriters...)

	if len(conn.writers) == 0 {
		_ = device.Disconnect()
		return nil, &clientpkg.OpError{Kind: clientpkg.ErrProtocol, Op: "discover_characteristics", Err: fmt.Errorf("no characteristics available")}
	}

	return conn, nil
}

func addressMatchesScanValue(address transport.Address, scanValue string) bool {
	parsed, err := transport.ParseAddress(scanValue)
	if err != nil {
		return false
	}
	return parsed.Kind == address.Kind && parsed.Value == address.Value
}

func scanForAddress(ctx context.Context, address transport.Address, scan func(func(scanCandidate)) error, stopScan func() error) (tinybt.Address, error) {
	scanCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	found := make(chan tinybt.Address, 1)
	scanErr := make(chan error, 1)
	var stopOnce sync.Once
	stop := func() {
		stopOnce.Do(func() {
			if stopScan != nil {
				_ = stopScan()
			}
		})
	}

	go func() {
		<-scanCtx.Done()
		stop()
	}()

	go func() {
		scanErr <- scan(func(candidate scanCandidate) {
			if !addressMatchesScanValue(address, candidate.value) {
				return
			}
			select {
			case found <- candidate.address:
			default:
			}
			stop()
		})
	}()

	select {
	case <-scanCtx.Done():
		stop()
		return tinybt.Address{}, scanCtx.Err()
	case target := <-found:
		cancel()
		if err := <-scanErr; err != nil {
			return tinybt.Address{}, err
		}
		return target, nil
	case err := <-scanErr:
		if err != nil {
			return tinybt.Address{}, err
		}
		return tinybt.Address{}, fmt.Errorf("device %s not found", address.Value)
	}
}

func (c *Connection) handleNotification(buf []byte) {
	c.mu.Lock()
	packets := c.assembler.Push(buf)
	c.mu.Unlock()

	for _, pkt := range packets {
		select {
		case c.incoming <- pkt:
		default:
		}
	}
}

func (c *Connection) Exchange(ctx context.Context, packet protocol.Packet, responseType byte) (protocol.Packet, error) {
	if err := c.Write(ctx, packet); err != nil {
		return protocol.Packet{}, err
	}

	timeout := time.NewTimer(c.transceiveTimeout)
	defer timeout.Stop()
	for {
		select {
		case <-ctx.Done():
			return protocol.Packet{}, &clientpkg.OpError{Kind: clientpkg.ErrTimeout, Op: "exchange", Request: packet.Type, Err: ctx.Err()}
		case <-timeout.C:
			return protocol.Packet{}, &clientpkg.OpError{Kind: clientpkg.ErrTimeout, Op: "exchange", Request: packet.Type, Err: fmt.Errorf("response %d not received", responseType)}
		case pkt := <-c.incoming:
			if pkt.Type == responseType {
				return pkt, nil
			}
		}
	}
}

func (c *Connection) Write(ctx context.Context, packet protocol.Packet) error {
	raw := packet.MarshalBinary()
	c.mu.Lock()
	preferred := c.preferredWriter
	writers := append([]writeCharacteristic(nil), c.writers...)
	c.mu.Unlock()

	var lastErr error
	tryWrite := func(index int) bool {
		if index < 0 || index >= len(writers) {
			return false
		}
		char := writers[index]
		if _, err := char.WriteWithoutResponse(raw); err == nil {
			c.mu.Lock()
			c.preferredWriter = index
			c.mu.Unlock()
			return true
		} else {
			lastErr = err
		}
		if _, err := char.Write(raw); err == nil {
			c.mu.Lock()
			c.preferredWriter = index
			c.mu.Unlock()
			return true
		} else {
			lastErr = err
		}
		return false
	}

	if tryWrite(preferred) {
		return nil
	}
	for index := range writers {
		if index == preferred {
			continue
		}
		if tryWrite(index) {
			return nil
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no writable characteristic accepted packet type %d", packet.Type)
	}
	select {
	case <-ctx.Done():
		return &clientpkg.OpError{Kind: clientpkg.ErrTimeout, Op: "write", Request: packet.Type, Err: ctx.Err()}
	default:
		return &clientpkg.OpError{Kind: clientpkg.ErrProtocol, Op: "write", Request: packet.Type, Err: lastErr}
	}
}

func (c *Connection) Close() error {
	var err error
	c.closeOnce.Do(func() { err = c.device.Disconnect() })
	return err
}

func (a *packetAssembler) Push(chunk []byte) []protocol.Packet {
	if len(chunk) == 0 {
		return nil
	}
	a.buf = append(a.buf, chunk...)
	packets := make([]protocol.Packet, 0)
	header := []byte{protocol.HeaderA, protocol.HeaderB}

	for {
		start := bytes.Index(a.buf, header)
		if start < 0 {
			if len(a.buf) > 0 && a.buf[len(a.buf)-1] == protocol.HeaderA {
				a.buf = a.buf[len(a.buf)-1:]
			} else {
				a.buf = nil
			}
			break
		}
		if start > 0 {
			a.buf = a.buf[start:]
		}
		if len(a.buf) < 4 {
			break
		}

		packetLen := int(a.buf[3]) + 7
		if packetLen < 7 {
			a.buf = a.buf[1:]
			continue
		}
		if len(a.buf) < packetLen {
			break
		}

		pkt, err := protocol.ParsePacket(append([]byte(nil), a.buf[:packetLen]...))
		if err != nil {
			a.buf = a.buf[1:]
			continue
		}
		packets = append(packets, pkt)
		a.buf = a.buf[packetLen:]
	}

	return packets
}
