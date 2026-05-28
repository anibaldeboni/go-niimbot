package bluetooth

import (
	"context"
	"errors"
	"testing"

	"github.com/anibaldeboni/go-niimbot/transport"

	"github.com/anibaldeboni/go-niimbot/protocol"

	clientpkg "github.com/anibaldeboni/go-niimbot/client"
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
