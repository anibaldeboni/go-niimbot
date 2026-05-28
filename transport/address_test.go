package transport

import "testing"

func TestParseAddressAcceptsCanonicalUUID(t *testing.T) {
	addr, err := ParseAddress("0cba2dd2-4212-c210-9e05-7a96a22967a7")
	if err != nil {
		t.Fatalf("ParseAddress error = %v", err)
	}
	if addr.Kind != AddressKindUUID {
		t.Fatalf("Kind = %q, want %q", addr.Kind, AddressKindUUID)
	}
	if addr.Value != "0cba2dd2-4212-c210-9e05-7a96a22967a7" {
		t.Fatalf("Value = %q, want canonical uuid", addr.Value)
	}
}

func TestParseAddressRejectsUUIDWithoutHyphen(t *testing.T) {
	_, err := ParseAddress("0cba2dd24212c2109e057a96a22967a7")
	if err == nil {
		t.Fatal("ParseAddress returned nil error")
	}
}

func TestParseAddressAcceptsMAC(t *testing.T) {
	addr, err := ParseAddress("AA:BB:CC:DD:EE:FF")
	if err != nil {
		t.Fatalf("ParseAddress error = %v", err)
	}
	if addr.Kind != AddressKindMAC {
		t.Fatalf("Kind = %q, want %q", addr.Kind, AddressKindMAC)
	}
}
