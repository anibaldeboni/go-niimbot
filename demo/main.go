package main

import (
	"context"
	"image"
	"os"
	"time"

	"github.com/anibaldeboni/go-niimbot/client"
	"github.com/anibaldeboni/go-niimbot/demo/app"
	"github.com/anibaldeboni/go-niimbot/demo/discovery"
	"github.com/anibaldeboni/go-niimbot/demo/label"
	"github.com/anibaldeboni/go-niimbot/transport"
	"github.com/anibaldeboni/go-niimbot/transport/bluetooth"
)

const (
	labelWidthMM  = 50.0
	labelHeightMM = 15.0
	printerDPI    = 203
)

type clientPrinter struct {
	client *client.Client
}

func (p clientPrinter) Print(ctx context.Context, address transport.Address, img image.Image) error {
	_, err := p.client.PrintImage(ctx, client.PrintOptions{
		Address:   address,
		LabelType: 1,
		Density:   2,
		Quantity:  1,
		Image:     img,
	})
	return err
}

type labelComposer struct {
	cfg label.LabelConfig
}

func (c labelComposer) Compose(now time.Time) (image.Image, error) {
	return label.ComposeLabel(c.cfg, "github.com/anibaldeboni/go-niimbot", label.FormatTimestamp(now))
}

func main() {
	scanner := discovery.NewBluetoothScanner()
	dialer := bluetooth.NewDialer()
	printerClient := client.NewWithDialer(client.Config{}, dialer)
	composer := labelComposer{cfg: label.LabelConfig{WidthMM: labelWidthMM, HeightMM: labelHeightMM, DPI: printerDPI}}

	runner := app.NewRunner(os.Stdin, os.Stdout, scanner, clientPrinter{client: printerClient}, composer)
	if err := runner.Run(context.Background()); err != nil {
		_, _ = os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
}
