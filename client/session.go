package client

import (
	"context"
	"encoding/binary"
	"fmt"
	"sync"

	"github.com/anibaldeboni/go-niimbot/protocol"
	"github.com/anibaldeboni/go-niimbot/transport"
)

type Session struct {
	conn   transport.Connection
	config Config
	once   sync.Once
}

func (s *Session) Close() error {
	var err error
	s.once.Do(func() { err = s.conn.Close() })
	return err
}

func (s *Session) GetInfo(ctx context.Context, key protocol.InfoKey) (InfoValue, error) {
	pkt, err := s.exchange(ctx, protocol.GetInfo, []byte{byte(key)}, byte(key), "get_info")
	if err != nil {
		return InfoValue{}, err
	}
	value := InfoValue{Raw: append([]byte(nil), pkt.Data...)}
	switch key {
	case protocol.InfoDeviceSerial:
		value.String = fmt.Sprintf("%x", pkt.Data)
	case protocol.InfoSoftVersion, protocol.InfoHardVersion:
		value.Uint = uint32(binary.BigEndian.Uint16(pkt.Data))
		value.Version = float64(value.Uint) / 100
	default:
		if len(pkt.Data) == 2 {
			value.Uint = uint32(binary.BigEndian.Uint16(pkt.Data))
		} else if len(pkt.Data) == 1 {
			value.Uint = uint32(pkt.Data[0])
		}
	}
	return value, nil
}

func (s *Session) GetRFID(ctx context.Context) (RFIDInfo, error) {
	pkt, err := s.exchange(ctx, protocol.GetRFID, []byte{0x01}, 1, "get_rfid")
	if err != nil {
		return RFIDInfo{}, err
	}
	if len(pkt.Data) == 0 || pkt.Data[0] == 0 {
		return RFIDInfo{}, nil
	}

	info := RFIDInfo{UUID: fmt.Sprintf("%x", pkt.Data[:8])}
	index := 8
	barcodeLen := int(pkt.Data[index])
	index++
	info.Barcode = string(pkt.Data[index : index+barcodeLen])
	index += barcodeLen
	serialLen := int(pkt.Data[index])
	index++
	info.Serial = string(pkt.Data[index : index+serialLen])
	index += serialLen
	info.TotalLen = binary.BigEndian.Uint16(pkt.Data[index : index+2])
	info.UsedLen = binary.BigEndian.Uint16(pkt.Data[index+2 : index+4])
	info.Type = pkt.Data[index+4]
	return info, nil
}

func (s *Session) GetPrintStatus(ctx context.Context) (PrintStatus, error) {
	pkt, err := s.exchange(ctx, protocol.GetPrintStatus, []byte{0x01}, 16, "get_print_status")
	if err != nil {
		return PrintStatus{}, err
	}
	return PrintStatus{
		Page:      binary.BigEndian.Uint16(pkt.Data[:2]),
		Progress1: pkt.Data[2],
		Progress2: pkt.Data[3],
	}, nil
}

func (s *Session) SetLabelType(ctx context.Context, value uint8) error {
	_, err := s.exchange(ctx, protocol.SetLabelType, []byte{value}, 16, "set_label_type")
	return err
}

func (s *Session) SetLabelDensity(ctx context.Context, value uint8) error {
	_, err := s.exchange(ctx, protocol.SetLabelDensity, []byte{value}, 16, "set_label_density")
	return err
}

func (s *Session) StartPrint(ctx context.Context) error {
	_, err := s.exchange(ctx, protocol.StartPrint, []byte{0x01}, 1, "start_print")
	return err
}

func (s *Session) EndPrint(ctx context.Context) error {
	_, err := s.exchange(ctx, protocol.EndPrint, []byte{0x01}, 1, "end_print")
	return err
}

func (s *Session) StartPagePrint(ctx context.Context) error {
	_, err := s.exchange(ctx, protocol.StartPagePrint, []byte{0x01}, 1, "start_page_print")
	return err
}

func (s *Session) EndPagePrint(ctx context.Context) error {
	_, err := s.exchange(ctx, protocol.EndPagePrint, []byte{0x01}, 1, "end_page_print")
	return err
}

func (s *Session) AllowPrintClear(ctx context.Context) error {
	_, err := s.exchange(ctx, protocol.AllowPrintClear, []byte{0x01}, 16, "allow_print_clear")
	return err
}

func (s *Session) Heartbeat(ctx context.Context) (HeartbeatStatus, error) {
	pkt, err := s.exchange(ctx, protocol.Heartbeat, []byte{0x01}, 1, "heartbeat")
	if err != nil {
		return HeartbeatStatus{}, err
	}

	ptr := func(value byte) *uint8 {
		copyValue := value
		return &copyValue
	}

	status := HeartbeatStatus{}
	switch len(pkt.Data) {
	case 20:
		status.PaperState = ptr(pkt.Data[18])
		status.RFIDRead = ptr(pkt.Data[19])
	case 13:
		status.ClosingState = ptr(pkt.Data[9])
		status.PowerLevel = ptr(pkt.Data[10])
		status.PaperState = ptr(pkt.Data[11])
		status.RFIDRead = ptr(pkt.Data[12])
	case 19:
		status.ClosingState = ptr(pkt.Data[15])
		status.PowerLevel = ptr(pkt.Data[16])
		status.PaperState = ptr(pkt.Data[17])
		status.RFIDRead = ptr(pkt.Data[18])
	case 10:
		status.ClosingState = ptr(pkt.Data[8])
		status.PowerLevel = ptr(pkt.Data[9])
		status.RFIDRead = ptr(pkt.Data[8])
	case 9:
		status.ClosingState = ptr(pkt.Data[8])
	}
	return status, nil
}

func (s *Session) SetDimension(ctx context.Context, width, height uint16) error {
	payload := []byte{0, 0, 0, 0}
	binary.BigEndian.PutUint16(payload[:2], width)
	binary.BigEndian.PutUint16(payload[2:], height)
	_, err := s.exchange(ctx, protocol.SetDimension, payload, 1, "set_dimension")
	return err
}

func (s *Session) SetQuantity(ctx context.Context, quantity uint16) error {
	payload := []byte{0, 0}
	binary.BigEndian.PutUint16(payload, quantity)
	_, err := s.exchange(ctx, protocol.SetQuantity, payload, 1, "set_quantity")
	return err
}

func (s *Session) exchange(ctx context.Context, code protocol.RequestCode, payload []byte, responseOffset byte, op string) (protocol.Packet, error) {
	pkt, err := s.conn.Exchange(ctx, protocol.Packet{Type: byte(code), Data: payload}, protocol.ResponseCode(code, responseOffset))
	if err != nil {
		return protocol.Packet{}, &OpError{Kind: ErrProtocol, Op: op, Request: byte(code), Err: err}
	}
	return pkt, nil
}
