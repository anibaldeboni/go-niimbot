package testutil

import (
	"bytes"
	"context"
	"fmt"
	"sync"

	"github.com/anibaldeboni/go-niimbot/transport"

	"github.com/anibaldeboni/go-niimbot/protocol"
)

type ExchangeStep struct {
	RequestType  byte
	RequestData  []byte
	ResponseType byte
	ResponseData []byte
}

type ScriptedDialer struct {
	steps []ExchangeStep
}

func NewScriptedDialer(steps []ExchangeStep) *ScriptedDialer {
	return &ScriptedDialer{steps: append([]ExchangeStep(nil), steps...)}
}

type RecordingDialer struct {
	*ScriptedDialer
	mu       sync.Mutex
	recorded []byte
}

func NewRecordingDialer(steps []ExchangeStep) *RecordingDialer {
	return &RecordingDialer{ScriptedDialer: NewScriptedDialer(steps)}
}

func (d *ScriptedDialer) Dial(context.Context, transport.Address, transport.Config) (transport.Connection, error) {
	return &scriptedConnection{steps: append([]ExchangeStep(nil), d.steps...)}, nil
}

func (d *RecordingDialer) Dial(ctx context.Context, address transport.Address, cfg transport.Config) (transport.Connection, error) {
	conn, err := d.ScriptedDialer.Dial(ctx, address, cfg)
	if err != nil {
		return nil, err
	}
	return &recordingConnection{Connection: conn, parent: d}, nil
}

func (d *RecordingDialer) RecordedTypes() []byte {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]byte(nil), d.recorded...)
}

type FailingDialer struct {
	failCount int
	err       error
	attempts  int
}

func NewFailingDialer(failCount int, err error) *FailingDialer {
	return &FailingDialer{failCount: failCount, err: err}
}

func (d *FailingDialer) Dial(context.Context, transport.Address, transport.Config) (transport.Connection, error) {
	d.attempts++
	if d.attempts <= d.failCount {
		return nil, d.err
	}
	return &scriptedConnection{}, nil
}

func (d *FailingDialer) Attempts() int { return d.attempts }

type scriptedConnection struct {
	steps  []ExchangeStep
	closed bool
}

type recordingConnection struct {
	transport.Connection
	parent *RecordingDialer
}

func (c *scriptedConnection) Exchange(_ context.Context, packet protocol.Packet, responseType byte) (protocol.Packet, error) {
	if len(c.steps) == 0 {
		return protocol.Packet{}, fmt.Errorf("unexpected exchange: %d", packet.Type)
	}
	step := c.steps[0]
	c.steps = c.steps[1:]
	if packet.Type != step.RequestType || !bytes.Equal(packet.Data, step.RequestData) {
		return protocol.Packet{}, fmt.Errorf("unexpected request: type=%d data=%x", packet.Type, packet.Data)
	}
	if responseType != step.ResponseType {
		return protocol.Packet{}, fmt.Errorf("unexpected response type: %d", responseType)
	}
	return protocol.Packet{Type: step.ResponseType, Data: append([]byte(nil), step.ResponseData...)}, nil
}

func (c *recordingConnection) Exchange(ctx context.Context, packet protocol.Packet, responseType byte) (protocol.Packet, error) {
	c.parent.mu.Lock()
	c.parent.recorded = append(c.parent.recorded, packet.Type)
	c.parent.mu.Unlock()
	return c.Connection.Exchange(ctx, packet, responseType)
}

func (c *scriptedConnection) Write(context.Context, protocol.Packet) error { return nil }

func (c *recordingConnection) Write(ctx context.Context, packet protocol.Packet) error {
	c.parent.mu.Lock()
	c.parent.recorded = append(c.parent.recorded, packet.Type)
	c.parent.mu.Unlock()
	return c.Connection.Write(ctx, packet)
}

func (c *scriptedConnection) Close() error {
	c.closed = true
	return nil
}
