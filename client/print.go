package client

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/anibaldeboni/go-niimbot/protocol"

	niiencoding "github.com/anibaldeboni/go-niimbot/encoding"
)

func (c *Client) PrintImage(ctx context.Context, opts PrintOptions) (PrintResult, error) {
	startedAt := time.Now()
	if err := validatePrintOptions(opts); err != nil {
		return PrintResult{}, err
	}

	lines, err := niiencoding.EncodeImage(opts.Image)
	if err != nil {
		return PrintResult{}, &OpError{Kind: ErrValidation, Op: "encode_image", Err: err}
	}

	var session *Session
	for attempt := 1; attempt <= c.config.RetryLimit; attempt++ {
		session, err = c.Open(ctx, opts.Address)
		if err == nil {
			break
		}

		var opErr *OpError
		if !errors.As(err, &opErr) || opErr.Kind != ErrConnect || attempt == c.config.RetryLimit {
			return PrintResult{}, err
		}
	}
	defer session.Close()

	cleanupNeeded := false
	defer func() {
		if cleanupNeeded {
			_ = session.EndPrint(context.Background())
		}
	}()

	if err := session.SetLabelType(ctx, opts.LabelType); err != nil {
		return PrintResult{}, err
	}
	if err := session.SetLabelDensity(ctx, opts.Density); err != nil {
		return PrintResult{}, err
	}
	if err := session.StartPrint(ctx); err != nil {
		return PrintResult{}, err
	}
	cleanupNeeded = true
	if err := session.AllowPrintClear(ctx); err != nil {
		return PrintResult{}, err
	}
	if err := session.StartPagePrint(ctx); err != nil {
		return PrintResult{}, err
	}
	if err := session.SetDimension(ctx, uint16(niiencoding.PrintWidth), uint16(len(lines))); err != nil {
		return PrintResult{}, err
	}
	if err := session.SetQuantity(ctx, opts.Quantity); err != nil {
		return PrintResult{}, err
	}

	for _, line := range lines {
		if err := session.conn.Write(ctx, protocol.Packet{Type: protocol.RasterLinePacketType, Data: line}); err != nil {
			return PrintResult{}, &OpError{Kind: ErrProtocol, Op: "write_raster", Request: protocol.RasterLinePacketType, Err: err}
		}
	}

	if err := session.EndPagePrint(ctx); err != nil {
		return PrintResult{}, err
	}

	status, err := waitForPrintedPage(ctx, session, opts.Quantity, c.config.PollInterval)
	if err != nil {
		return PrintResult{}, err
	}
	if err := session.EndPrint(ctx); err != nil {
		return PrintResult{}, err
	}
	cleanupNeeded = false

	return PrintResult{
		PagesPrinted: int(status.Page),
		Status:       status,
		StartedAt:    startedAt,
		FinishedAt:   time.Now(),
	}, nil
}

func validatePrintOptions(opts PrintOptions) error {
	if opts.Address.IsZero() {
		return &OpError{Kind: ErrValidation, Op: "validate_options", Err: fmt.Errorf("%w: address is required", ErrValidation)}
	}
	if opts.Image == nil {
		return &OpError{Kind: ErrValidation, Op: "validate_options", Err: fmt.Errorf("%w: image is required", ErrValidation)}
	}
	if opts.SkipCheck {
		return nil
	}
	if opts.LabelType < 1 || opts.LabelType > 3 {
		return &OpError{Kind: ErrValidation, Op: "validate_options", Err: fmt.Errorf("%w: label type must be between 1 and 3", ErrValidation)}
	}
	if opts.Density < 1 || opts.Density > 3 {
		return &OpError{Kind: ErrValidation, Op: "validate_options", Err: fmt.Errorf("%w: density must be between 1 and 3", ErrValidation)}
	}
	if opts.Quantity == 0 {
		return &OpError{Kind: ErrValidation, Op: "validate_options", Err: fmt.Errorf("%w: quantity must be greater than zero", ErrValidation)}
	}
	return nil
}

func waitForPrintedPage(ctx context.Context, session *Session, wantPages uint16, pollInterval time.Duration) (PrintStatus, error) {
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	for {
		status, err := session.GetPrintStatus(ctx)
		if err != nil {
			return PrintStatus{}, err
		}
		if status.Page >= wantPages {
			return status, nil
		}

		select {
		case <-ctx.Done():
			return PrintStatus{}, &OpError{Kind: ErrTimeout, Op: "wait_for_print_status", Err: ctx.Err()}
		case <-ticker.C:
		}
	}
}
