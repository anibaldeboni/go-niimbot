package transport

import (
	"fmt"
	"strings"

	uuid "github.com/google/uuid"
	tinybt "tinygo.org/x/bluetooth"
)

type AddressKind string

const (
	AddressKindMAC  AddressKind = "mac"
	AddressKindUUID AddressKind = "uuid"
)

type Address struct {
	Kind  AddressKind
	Value string
}

func ParseAddress(raw string) (Address, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return Address{}, fmt.Errorf("address is required")
	}

	if mac, err := tinybt.ParseMAC(raw); err == nil {
		return Address{Kind: AddressKindMAC, Value: mac.String()}, nil
	}

	parsedUUID, err := uuid.Parse(raw)
	if err != nil {
		return Address{}, fmt.Errorf("invalid address %q", raw)
	}
	canonical := parsedUUID.String()
	if raw != canonical {
		return Address{}, fmt.Errorf("invalid canonical uuid %q", raw)
	}

	return Address{Kind: AddressKindUUID, Value: canonical}, nil
}

func (a Address) IsZero() bool {
	return strings.TrimSpace(a.Value) == ""
}
