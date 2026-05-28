package client

import (
	"context"
	"encoding/binary"
	"testing"

	"github.com/anibaldeboni/go-niimbot/transport"

	"github.com/anibaldeboni/go-niimbot/protocol"

	"github.com/anibaldeboni/go-niimbot/internal/testutil"
)

func TestOpenUsesDialerAndDecodesInfo(t *testing.T) {
	dialer := testutil.NewScriptedDialer([]testutil.ExchangeStep{{
		RequestType:  byte(protocol.GetInfo),
		RequestData:  []byte{byte(protocol.InfoSoftVersion)},
		ResponseType: protocol.ResponseCode(protocol.GetInfo, byte(protocol.InfoSoftVersion)),
		ResponseData: []byte{0x00, 0x7b},
	}})

	client := NewWithDialer(Config{}, dialer)
	session, err := client.Open(context.Background(), mustParseAddress(t, "AA:BB:CC:DD:EE:FF"))
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer session.Close()

	value, err := session.GetInfo(context.Background(), protocol.InfoSoftVersion)
	if err != nil {
		t.Fatalf("GetInfo returned error: %v", err)
	}
	if value.Version != 1.23 {
		t.Fatalf("Version = %v, want 1.23", value.Version)
	}
}

func TestSessionParsesRFIDAndPrintStatus(t *testing.T) {
	payload := append([]byte{1, 2, 3, 4, 5, 6, 7, 8, 3}, []byte("ABC")...)
	payload = append(payload, 4)
	payload = append(payload, []byte("SN01")...)
	tail := make([]byte, 5)
	binary.BigEndian.PutUint16(tail[:2], 120)
	binary.BigEndian.PutUint16(tail[2:4], 90)
	tail[4] = 2
	payload = append(payload, tail...)

	dialer := testutil.NewScriptedDialer([]testutil.ExchangeStep{
		{
			RequestType:  byte(protocol.GetRFID),
			RequestData:  []byte{0x01},
			ResponseType: protocol.ResponseCode(protocol.GetRFID, 1),
			ResponseData: payload,
		},
		{
			RequestType:  byte(protocol.GetPrintStatus),
			RequestData:  []byte{0x01},
			ResponseType: protocol.ResponseCode(protocol.GetPrintStatus, 16),
			ResponseData: []byte{0x00, 0x02, 0x55, 0x66},
		},
	})

	session, err := NewWithDialer(Config{}, dialer).Open(context.Background(), mustParseAddress(t, "AA:BB:CC:DD:EE:FF"))
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer session.Close()

	info, err := session.GetRFID(context.Background())
	if err != nil {
		t.Fatalf("GetRFID returned error: %v", err)
	}
	if info.Serial != "SN01" || info.TotalLen != 120 || info.UsedLen != 90 || info.Type != 2 {
		t.Fatalf("unexpected RFID info: %#v", info)
	}

	status, err := session.GetPrintStatus(context.Background())
	if err != nil {
		t.Fatalf("GetPrintStatus returned error: %v", err)
	}
	if status.Page != 2 || status.Progress1 != 0x55 || status.Progress2 != 0x66 {
		t.Fatalf("unexpected status: %#v", status)
	}
}

func TestSessionParsesHeartbeatPayload(t *testing.T) {
	dialer := testutil.NewScriptedDialer([]testutil.ExchangeStep{{
		RequestType:  byte(protocol.Heartbeat),
		RequestData:  []byte{0x01},
		ResponseType: protocol.ResponseCode(protocol.Heartbeat, 1),
		ResponseData: []byte{0, 0, 0, 0, 0, 0, 0, 0, 9, 8, 7, 6, 5},
	}})

	session, err := NewWithDialer(Config{}, dialer).Open(context.Background(), mustParseAddress(t, "AA:BB:CC:DD:EE:FF"))
	if err != nil {
		t.Fatalf("Open returned error: %v", err)
	}
	defer session.Close()

	heartbeat, err := session.Heartbeat(context.Background())
	if err != nil {
		t.Fatalf("Heartbeat returned error: %v", err)
	}
	if heartbeat.ClosingState == nil || *heartbeat.ClosingState != 8 {
		t.Fatalf("ClosingState = %#v, want 8", heartbeat.ClosingState)
	}
	if heartbeat.PowerLevel == nil || *heartbeat.PowerLevel != 7 {
		t.Fatalf("PowerLevel = %#v, want 7", heartbeat.PowerLevel)
	}
	if heartbeat.PaperState == nil || *heartbeat.PaperState != 6 {
		t.Fatalf("PaperState = %#v, want 6", heartbeat.PaperState)
	}
	if heartbeat.RFIDRead == nil || *heartbeat.RFIDRead != 5 {
		t.Fatalf("RFIDRead = %#v, want 5", heartbeat.RFIDRead)
	}
}

func TestOpenRejectsZeroAddress(t *testing.T) {
	c := NewWithDialer(Config{}, testutil.NewScriptedDialer(nil))
	_, err := c.Open(context.Background(), transport.Address{})
	if err == nil {
		t.Fatal("Open returned nil error")
	}
}
