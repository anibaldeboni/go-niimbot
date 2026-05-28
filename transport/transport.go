package transport

import (
	"context"
	"time"

	"github.com/anibaldeboni/go-niimbot/protocol"
)

type Config struct {
	ConnectTimeout    time.Duration
	TransceiveTimeout time.Duration
}

type Dialer interface {
	Dial(ctx context.Context, address Address, cfg Config) (Connection, error)
}

type Connection interface {
	Exchange(ctx context.Context, packet protocol.Packet, responseType byte) (protocol.Packet, error)
	Write(ctx context.Context, packet protocol.Packet) error
	Close() error
}
