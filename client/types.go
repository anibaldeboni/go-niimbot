package client

import (
	"image"
	"time"

	"github.com/anibaldeboni/go-niimbot/transport"
)

type Config struct {
	RetryLimit        int
	ConnectTimeout    time.Duration
	TransceiveTimeout time.Duration
	PollInterval      time.Duration
}

type PrintOptions struct {
	Address   transport.Address
	LabelType uint8
	Density   uint8
	Quantity  uint16
	Image     image.Image
	SkipCheck bool
}

type PrintStatus struct {
	Page      uint16
	Progress1 uint8
	Progress2 uint8
}

type PrintResult struct {
	PagesPrinted int
	Status       PrintStatus
	StartedAt    time.Time
	FinishedAt   time.Time
	Warnings     []string
}

type RFIDInfo struct {
	UUID     string
	Barcode  string
	Serial   string
	UsedLen  uint16
	TotalLen uint16
	Type     uint8
}

type HeartbeatStatus struct {
	ClosingState *uint8
	PowerLevel   *uint8
	PaperState   *uint8
	RFIDRead     *uint8
}

type InfoValue struct {
	Raw     []byte
	Uint    uint32
	String  string
	Version float64
}
