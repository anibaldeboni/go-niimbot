package protocol

import "fmt"

type Packet struct {
	Type byte
	Data []byte
}

func (p Packet) MarshalBinary() []byte {
	checksum := Checksum(p.Type, p.Data)
	encoded := make([]byte, 0, len(p.Data)+7)
	encoded = append(encoded, HeaderA, HeaderB, p.Type, byte(len(p.Data)))
	encoded = append(encoded, p.Data...)
	encoded = append(encoded, checksum, FooterA, FooterB)
	return encoded
}

func ParsePacket(raw []byte) (Packet, error) {
	if len(raw) < 7 {
		return Packet{}, fmt.Errorf("packet too short")
	}
	if raw[0] != HeaderA || raw[1] != HeaderB {
		return Packet{}, fmt.Errorf("invalid packet header")
	}
	if raw[len(raw)-2] != FooterA || raw[len(raw)-1] != FooterB {
		return Packet{}, fmt.Errorf("invalid packet footer")
	}

	length := int(raw[3])
	if len(raw) != length+7 {
		return Packet{}, fmt.Errorf("length mismatch")
	}

	pkt := Packet{Type: raw[2], Data: append([]byte(nil), raw[4:4+length]...)}
	if raw[4+length] != Checksum(pkt.Type, pkt.Data) {
		return Packet{}, fmt.Errorf("invalid checksum")
	}

	return pkt, nil
}

func Checksum(packetType byte, data []byte) byte {
	checksum := packetType ^ byte(len(data))
	for _, value := range data {
		checksum ^= value
	}
	return checksum
}
