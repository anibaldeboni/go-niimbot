package client

import (
	"context"
	"errors"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/anibaldeboni/go-niimbot/protocol"
	"github.com/anibaldeboni/go-niimbot/transport"

	"github.com/anibaldeboni/go-niimbot/internal/testutil"
)

func mustParseAddress(t *testing.T, raw string) transport.Address {
	t.Helper()
	addr, err := transport.ParseAddress(raw)
	if err != nil {
		t.Fatalf("ParseAddress(%q) error: %v", raw, err)
	}
	return addr
}

func TestPrintImageRunsExpectedCommandSequence(t *testing.T) {
	img := image.NewGray(image.Rect(0, 0, 96, 2))
	for x := 0; x < 96; x++ {
		img.SetGray(x, 0, color.Gray{Y: 0})
		img.SetGray(x, 1, color.Gray{Y: 255})
	}

	dialer := testutil.NewRecordingDialer([]testutil.ExchangeStep{
		{RequestType: byte(protocol.SetLabelType), RequestData: []byte{1}, ResponseType: protocol.ResponseCode(protocol.SetLabelType, 16), ResponseData: []byte{1}},
		{RequestType: byte(protocol.SetLabelDensity), RequestData: []byte{2}, ResponseType: protocol.ResponseCode(protocol.SetLabelDensity, 16), ResponseData: []byte{1}},
		{RequestType: byte(protocol.StartPrint), RequestData: []byte{1}, ResponseType: protocol.ResponseCode(protocol.StartPrint, 1), ResponseData: []byte{1}},
		{RequestType: byte(protocol.AllowPrintClear), RequestData: []byte{1}, ResponseType: protocol.ResponseCode(protocol.AllowPrintClear, 16), ResponseData: []byte{1}},
		{RequestType: byte(protocol.StartPagePrint), RequestData: []byte{1}, ResponseType: protocol.ResponseCode(protocol.StartPagePrint, 1), ResponseData: []byte{1}},
		{RequestType: byte(protocol.SetDimension), RequestData: []byte{0, 96, 0, 2}, ResponseType: protocol.ResponseCode(protocol.SetDimension, 1), ResponseData: []byte{1}},
		{RequestType: byte(protocol.SetQuantity), RequestData: []byte{0, 1}, ResponseType: protocol.ResponseCode(protocol.SetQuantity, 1), ResponseData: []byte{1}},
		{RequestType: byte(protocol.EndPagePrint), RequestData: []byte{1}, ResponseType: protocol.ResponseCode(protocol.EndPagePrint, 1), ResponseData: []byte{1}},
		{RequestType: byte(protocol.GetPrintStatus), RequestData: []byte{1}, ResponseType: protocol.ResponseCode(protocol.GetPrintStatus, 16), ResponseData: []byte{0, 1, 100, 100}},
		{RequestType: byte(protocol.EndPrint), RequestData: []byte{1}, ResponseType: protocol.ResponseCode(protocol.EndPrint, 1), ResponseData: []byte{1}},
	})

	result, err := NewWithDialer(Config{PollInterval: time.Millisecond}, dialer).PrintImage(context.Background(), PrintOptions{
		Address:   mustParseAddress(t, "AA:BB:CC:DD:EE:FF"),
		LabelType: 1,
		Density:   2,
		Quantity:  1,
		Image:     img,
	})
	if err != nil {
		t.Fatalf("PrintImage returned error: %v", err)
	}
	if result.PagesPrinted != 1 || result.Status.Page != 1 {
		t.Fatalf("unexpected result: %#v", result)
	}

	got := dialer.RecordedTypes()
	want := []byte{
		byte(protocol.SetLabelType),
		byte(protocol.SetLabelDensity),
		byte(protocol.StartPrint),
		byte(protocol.AllowPrintClear),
		byte(protocol.StartPagePrint),
		byte(protocol.SetDimension),
		byte(protocol.SetQuantity),
		protocol.RasterLinePacketType,
		protocol.RasterLinePacketType,
		byte(protocol.EndPagePrint),
		byte(protocol.GetPrintStatus),
		byte(protocol.EndPrint),
	}
	if len(got) != len(want) {
		t.Fatalf("recorded len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("command[%d] = %d, want %d", i, got[i], want[i])
		}
	}
}

func TestPrintImageRetriesTransientDialErrors(t *testing.T) {
	dialer := testutil.NewFailingDialer(2, errors.New("temporary dial failure"))
	client := NewWithDialer(Config{RetryLimit: 3}, dialer)
	_, err := client.PrintImage(context.Background(), PrintOptions{Address: mustParseAddress(t, "AA:BB:CC:DD:EE:FF"), SkipCheck: true, Image: image.NewGray(image.Rect(0, 0, 96, 1))})
	if err == nil {
		t.Fatal("PrintImage returned nil error")
	}
	if dialer.Attempts() != 3 {
		t.Fatalf("Attempts = %d, want 3", dialer.Attempts())
	}
}
