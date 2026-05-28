package protocol

import (
	"bytes"
	"testing"
)

func TestPacketRoundTrip(t *testing.T) {
	pkt := Packet{Type: byte(SetQuantity), Data: []byte{0x00, 0x02}}

	encoded := pkt.MarshalBinary()
	decoded, err := ParsePacket(encoded)
	if err != nil {
		t.Fatalf("ParsePacket returned error: %v", err)
	}
	if decoded.Type != pkt.Type {
		t.Fatalf("Type = %d, want %d", decoded.Type, pkt.Type)
	}
	if !bytes.Equal(decoded.Data, pkt.Data) {
		t.Fatalf("Data = %x, want %x", decoded.Data, pkt.Data)
	}
}

func TestParsePacketRejectsBadChecksum(t *testing.T) {
	raw := []byte{0x55, 0x55, 0x15, 0x02, 0x00, 0x01, 0x99, 0xaa, 0xaa}
	if _, err := ParsePacket(raw); err == nil {
		t.Fatal("ParsePacket returned nil error for invalid checksum")
	}
}
