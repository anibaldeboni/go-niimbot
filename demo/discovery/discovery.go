package discovery

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/anibaldeboni/go-niimbot/internal/btenable"
	"github.com/anibaldeboni/go-niimbot/transport"

	tinybt "tinygo.org/x/bluetooth"
)

const defaultUnknownName = "unknown"

type Device struct {
	Name      string
	Address   transport.Address
	Candidate bool
}

type Scanner interface {
	Scan(ctx context.Context, timeout time.Duration) ([]Device, error)
}

func DedupByAddress(in []Device) []Device {
	seen := make(map[string]struct{}, len(in))
	out := make([]Device, 0, len(in))

	for _, device := range in {
		if device.Address.IsZero() {
			continue
		}

		key := string(device.Address.Kind) + ":" + device.Address.Value
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		if strings.TrimSpace(device.Name) == "" {
			device.Name = defaultUnknownName
		}
		out = append(out, device)
	}

	return out
}

func MarkCandidates(in []Device) []Device {
	out := append([]Device(nil), in...)
	for i := range out {
		name := strings.ToLower(out[i].Name)
		out[i].Candidate = strings.Contains(name, "niimbot") || strings.Contains(name, "d110")
	}
	return out
}

type BluetoothScanner struct {
	Adapter *tinybt.Adapter

	// adapterImpl enables deterministic tests without BLE hardware.
	adapterImpl scannerAdapter
}

func NewBluetoothScanner() *BluetoothScanner {
	return &BluetoothScanner{Adapter: tinybt.DefaultAdapter}
}

func (s *BluetoothScanner) Scan(ctx context.Context, timeout time.Duration) ([]Device, error) {
	adapter := s.scanAdapter()
	if adapter == nil {
		return nil, fmt.Errorf("bluetooth adapter not configured")
	}
	if err := adapter.Enable(); err != nil {
		return nil, fmt.Errorf("enable adapter: %w", err)
	}

	scanCtx, cancel := withOptionalTimeout(ctx, timeout)
	defer cancel()

	var (
		mu    sync.Mutex
		found = make([]Device, 0, 16)
	)

	scanDone := make(chan error, 1)
	var stopOnce sync.Once
	stopScan := func() {
		stopOnce.Do(func() {
			_ = adapter.StopScan()
		})
	}

	go func() {
		<-scanCtx.Done()
		stopScan()
	}()

	go func() {
		scanDone <- adapter.Scan(func(result scanResult) {
			address, err := transport.ParseAddress(result.AddressString())
			if err != nil {
				return
			}
			mu.Lock()
			found = append(found, Device{Name: result.LocalName(), Address: address})
			mu.Unlock()
		})
	}()

	scanErr := <-scanDone
	if scanErr != nil && scanCtx.Err() == nil {
		return nil, fmt.Errorf("scan: %w", scanErr)
	}

	if scanCtx.Err() != nil && !errors.Is(scanCtx.Err(), context.Canceled) && !errors.Is(scanCtx.Err(), context.DeadlineExceeded) {
		return nil, scanCtx.Err()
	}

	mu.Lock()
	devices := append([]Device(nil), found...)
	mu.Unlock()

	return MarkCandidates(DedupByAddress(devices)), nil
}

func (s *BluetoothScanner) scanAdapter() scannerAdapter {
	if s == nil {
		return nil
	}
	if s.adapterImpl != nil {
		return s.adapterImpl
	}
	if s.Adapter == nil {
		return nil
	}
	return tinyAdapterWrapper{adapter: s.Adapter}
}

func withOptionalTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout > 0 {
		return context.WithTimeout(ctx, timeout)
	}
	return context.WithCancel(ctx)
}

type scanResult interface {
	LocalName() string
	AddressString() string
}

type scannerAdapter interface {
	Enable() error
	Scan(func(scanResult)) error
	StopScan() error
}

type tinyAdapterWrapper struct {
	adapter *tinybt.Adapter
}

func (w tinyAdapterWrapper) Enable() error {
	return btenable.Enable(w.adapter)
}

func (w tinyAdapterWrapper) Scan(cb func(scanResult)) error {
	return w.adapter.Scan(func(_ *tinybt.Adapter, result tinybt.ScanResult) {
		cb(tinyScanResult{result: result})
	})
}

func (w tinyAdapterWrapper) StopScan() error {
	return w.adapter.StopScan()
}

type tinyScanResult struct {
	result tinybt.ScanResult
}

func (r tinyScanResult) LocalName() string {
	return r.result.LocalName()
}

func (r tinyScanResult) AddressString() string {
	return r.result.Address.String()
}
