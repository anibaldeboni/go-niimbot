package bluetooth

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/anibaldeboni/go-niimbot/transport"

	"github.com/anibaldeboni/go-niimbot/protocol"

	clientpkg "github.com/anibaldeboni/go-niimbot/client"
	tinybt "tinygo.org/x/bluetooth"
)

func TestValidateAddressRejectsMalformedMAC(t *testing.T) {
	if err := validateAddress(transport.Address{Kind: transport.AddressKindMAC, Value: "not-a-mac"}); err == nil {
		t.Fatal("validateAddress returned nil error")
	}
}

func TestValidateAddressAcceptsCanonicalUUID(t *testing.T) {
	err := validateAddress(transport.Address{Kind: transport.AddressKindUUID, Value: "0cba2dd2-4212-c210-9e05-7a96a22967a7"})
	if err != nil {
		t.Fatalf("validateAddress() error = %v", err)
	}
}

func TestAddressMatchesScanResultByUUID(t *testing.T) {
	addr := transport.Address{Kind: transport.AddressKindUUID, Value: "0cba2dd2-4212-c210-9e05-7a96a22967a7"}
	if !addressMatchesScanValue(addr, "0cba2dd2-4212-c210-9e05-7a96a22967a7") {
		t.Fatal("expected uuid match")
	}
}

func TestClassifyConnectErrorWrapsClientSentinel(t *testing.T) {
	err := classifyConnectError("enable_adapter", errors.New("adapter unavailable"))
	if !errors.Is(err, clientpkg.ErrConnect) {
		t.Fatalf("error %v does not wrap ErrConnect", err)
	}
}

func TestScanForAddressStopsScanOnceOnMatch(t *testing.T) {
	target := transport.Address{Kind: transport.AddressKindUUID, Value: "0cba2dd2-4212-c210-9e05-7a96a22967a7"}
	var rawTarget tinybt.Address
	rawTarget.Set(target.Value)

	var stopCalls atomic.Int32
	found, err := scanForAddress(context.Background(), target, func(cb func(scanCandidate)) error {
		cb(scanCandidate{address: rawTarget, value: target.Value})
		return nil
	}, func() error {
		if stopCalls.Add(1) > 1 {
			t.Fatal("StopScan called more than once")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("scanForAddress() error = %v", err)
	}
	if found.String() != rawTarget.String() {
		t.Fatalf("found = %q, want %q", found.String(), rawTarget.String())
	}
	if stopCalls.Load() != 1 {
		t.Fatalf("StopScan calls = %d, want 1", stopCalls.Load())
	}
}

func TestScanForAddressReturnsContextErrorWhenCanceled(t *testing.T) {
	target := transport.Address{Kind: transport.AddressKindMAC, Value: "AA:BB:CC:DD:EE:FF"}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var stopCalls atomic.Int32
	_, err := scanForAddress(ctx, target, func(cb func(scanCandidate)) error {
		<-ctx.Done()
		return nil
	}, func() error {
		stopCalls.Add(1)
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("scanForAddress() error = %v, want context canceled", err)
	}
	if stopCalls.Load() != 1 {
		t.Fatalf("StopScan calls = %d, want 1", stopCalls.Load())
	}
}

func TestScanForAddressReturnsScanError(t *testing.T) {
	target := transport.Address{Kind: transport.AddressKindMAC, Value: "AA:BB:CC:DD:EE:FF"}
	wantErr := errors.New("scan failed")

	var stopCalls atomic.Int32
	_, err := scanForAddress(context.Background(), target, func(cb func(scanCandidate)) error {
		return wantErr
	}, func() error {
		stopCalls.Add(1)
		return nil
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("scanForAddress() error = %v, want %v", err, wantErr)
	}
	if stopCalls.Load() != 0 {
		t.Fatalf("StopScan calls = %d, want 0", stopCalls.Load())
	}
}

func TestConnectionWriteCachesSuccessfulCharacteristic(t *testing.T) {
	first := &fakeCharacteristic{
		writeWithoutResponseErrs: []error{errors.New("write without response failed")},
		writeErrs:                []error{errors.New("write failed")},
	}
	second := &fakeCharacteristic{}

	conn := &Connection{
		writers:         []writeCharacteristic{first, second},
		incoming:        make(chan protocol.Packet, 1),
		preferredWriter: -1,
	}

	pkt := protocol.Packet{Type: byte(protocol.StartPrint), Data: []byte{0x01}}
	if err := conn.Write(context.Background(), pkt); err != nil {
		t.Fatalf("first Write returned error: %v", err)
	}
	if conn.preferredWriter != 1 {
		t.Fatalf("preferredWriter = %d, want 1", conn.preferredWriter)
	}

	if err := conn.Write(context.Background(), pkt); err != nil {
		t.Fatalf("second Write returned error: %v", err)
	}

	if first.writeWithoutResponseCalls != 1 || first.writeCalls != 1 {
		t.Fatalf("first characteristic was retried after preference set: wwr=%d write=%d", first.writeWithoutResponseCalls, first.writeCalls)
	}
	if second.writeWithoutResponseCalls != 2 {
		t.Fatalf("second characteristic write-without-response calls = %d, want 2", second.writeWithoutResponseCalls)
	}
	if second.writeCalls != 0 {
		t.Fatalf("second characteristic write calls = %d, want 0", second.writeCalls)
	}
}

func TestConnectionHandleNotificationReassemblesPackets(t *testing.T) {
	first := protocol.Packet{Type: byte(protocol.StartPrint), Data: []byte{0x01}}
	second := protocol.Packet{Type: byte(protocol.EndPrint), Data: []byte{0x01}}

	firstRaw := first.MarshalBinary()
	secondRaw := second.MarshalBinary()

	conn := &Connection{incoming: make(chan protocol.Packet, 4), preferredWriter: -1}
	conn.handleNotification(append([]byte{0x00, 0x44}, firstRaw[:5]...))
	conn.handleNotification(append(firstRaw[5:], secondRaw[:4]...))
	conn.handleNotification(secondRaw[4:])

	gotFirst := <-conn.incoming
	gotSecond := <-conn.incoming

	if gotFirst.Type != first.Type || gotSecond.Type != second.Type {
		t.Fatalf("got packet types %d and %d, want %d and %d", gotFirst.Type, gotSecond.Type, first.Type, second.Type)
	}
	select {
	case extra := <-conn.incoming:
		t.Fatalf("unexpected extra packet: %#v", extra)
	default:
	}
}

type fakeCharacteristic struct {
	writeWithoutResponseErrs  []error
	writeErrs                 []error
	writeWithoutResponseCalls int
	writeCalls                int
}

func (f *fakeCharacteristic) WriteWithoutResponse([]byte) (int, error) {
	call := f.writeWithoutResponseCalls
	f.writeWithoutResponseCalls++
	if call < len(f.writeWithoutResponseErrs) && f.writeWithoutResponseErrs[call] != nil {
		return 0, f.writeWithoutResponseErrs[call]
	}
	return 1, nil
}

func (f *fakeCharacteristic) Write([]byte) (int, error) {
	call := f.writeCalls
	f.writeCalls++
	if call < len(f.writeErrs) && f.writeErrs[call] != nil {
		return 0, f.writeErrs[call]
	}
	return 1, nil
}
