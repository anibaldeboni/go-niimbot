package client

import (
	"context"
	"time"

	"github.com/anibaldeboni/go-niimbot/transport"
)

const (
	defaultRetryLimit        = 3
	defaultConnectTimeout    = 5 * time.Second
	defaultTransceiveTimeout = 3 * time.Second
	defaultPollInterval      = 500 * time.Millisecond
)

type Client struct {
	config Config
	dialer transport.Dialer
}

func New(cfg Config) *Client {
	return &Client{config: normalizeConfig(cfg)}
}

func NewWithDialer(cfg Config, dialer transport.Dialer) *Client {
	return &Client{config: normalizeConfig(cfg), dialer: dialer}
}

func (c *Client) Config() Config {
	if c == nil {
		return Config{}
	}
	return c.config
}

func (c *Client) Open(ctx context.Context, address transport.Address) (*Session, error) {
	if address.IsZero() {
		return nil, &OpError{Kind: ErrValidation, Op: "open", Err: ErrValidation}
	}
	if c == nil || c.dialer == nil {
		return nil, &OpError{Kind: ErrConnect, Op: "open", Err: ErrConnect}
	}
	conn, err := c.dialer.Dial(ctx, address, transport.Config{
		ConnectTimeout:    c.config.ConnectTimeout,
		TransceiveTimeout: c.config.TransceiveTimeout,
	})
	if err != nil {
		return nil, &OpError{Kind: ErrConnect, Op: "open", Err: err}
	}
	return &Session{conn: conn, config: c.config}, nil
}

func normalizeConfig(cfg Config) Config {
	if cfg.RetryLimit == 0 {
		cfg.RetryLimit = defaultRetryLimit
	}
	if cfg.ConnectTimeout == 0 {
		cfg.ConnectTimeout = defaultConnectTimeout
	}
	if cfg.TransceiveTimeout == 0 {
		cfg.TransceiveTimeout = defaultTransceiveTimeout
	}
	if cfg.PollInterval == 0 {
		cfg.PollInterval = defaultPollInterval
	}
	return cfg
}
