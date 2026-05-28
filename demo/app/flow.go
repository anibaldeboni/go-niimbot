package app

import (
	"bufio"
	"context"
	"fmt"
	"image"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/anibaldeboni/go-niimbot/demo/discovery"
	"github.com/anibaldeboni/go-niimbot/transport"
)

const (
	defaultScanTimeout = 5 * time.Second
	candidateMarker    = " | *"
)

// Runner executes the interactive demo flow.
type Runner interface {
	Run(ctx context.Context) error
}

// Printer sends a composed label image to a specific device.
type Printer interface {
	Print(ctx context.Context, address transport.Address, img image.Image) error
}

// Composer builds the label image for the current time.
type Composer interface {
	Compose(now time.Time) (image.Image, error)
}

type flowRunner struct {
	in          *bufio.Reader
	out         io.Writer
	scanner     discovery.Scanner
	printer     Printer
	composer    Composer
	scanTimeout time.Duration
	now         func() time.Time
}

func NewRunner(in io.Reader, out io.Writer, scanner discovery.Scanner, printer Printer, composer Composer) Runner {
	return &flowRunner{
		in:          bufio.NewReader(in),
		out:         out,
		scanner:     scanner,
		printer:     printer,
		composer:    composer,
		scanTimeout: defaultScanTimeout,
		now:         time.Now,
	}
}

func parseSelection(raw string, max int) (int, error) {
	if max <= 0 {
		return 0, fmt.Errorf("invalid selection")
	}

	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < 0 || n >= max {
		return 0, fmt.Errorf("invalid selection")
	}
	return n, nil
}

func parseConfirm(raw string) (bool, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "s":
		return true, nil
	case "n":
		return false, nil
	default:
		return false, fmt.Errorf("invalid confirmation")
	}
}

func (r *flowRunner) Run(ctx context.Context) error {
	for {
		devices, err := r.scanner.Scan(ctx, r.scanTimeout)
		if err != nil {
			return fmt.Errorf("scan devices: %w", err)
		}

		if len(devices) == 0 {
			fmt.Fprintln(r.out, "Nenhum dispositivo encontrado. [R]etry / [Q]uit")
			line, err := r.readLine()
			if err != nil {
				return err
			}

			switch strings.ToUpper(strings.TrimSpace(line)) {
			case "R":
				continue
			case "Q":
				return nil
			default:
				continue
			}
		}

		r.printDevices(devices)
		fmt.Fprintln(r.out, "Select device index:")

		selLine, err := r.readLine()
		if err != nil {
			return err
		}

		idx, err := parseSelection(selLine, len(devices))
		if err != nil {
			fmt.Fprintln(r.out, "invalid index")
			continue
		}

		picked := devices[idx]
		fmt.Fprintf(r.out, "Confirm print on %s [Address (MAC/UUID): %s]? [s/n]\n", picked.Name, picked.Address.Value)

		confirmLine, err := r.readLine()
		if err != nil {
			return err
		}

		ok, err := parseConfirm(confirmLine)
		if err != nil {
			fmt.Fprintln(r.out, "invalid confirmation")
			continue
		}
		if !ok {
			return nil
		}

		img, err := r.composer.Compose(r.now())
		if err != nil {
			return fmt.Errorf("compose label: %w", err)
		}

		if err := r.printer.Print(ctx, picked.Address, img); err != nil {
			return fmt.Errorf("print label: %w", err)
		}

		fmt.Fprintf(r.out, "Done (%s)\n", picked.Address.Value)
		return nil
	}
}

func (r *flowRunner) printDevices(devices []discovery.Device) {
	fmt.Fprintln(r.out, "Found devices (Address may be MAC or UUID depending on platform):")

	for i, device := range devices {
		name := strings.TrimSpace(device.Name)
		if name == "" {
			name = "unknown"
		}

		marker := ""
		if device.Candidate {
			marker = candidateMarker
		}

		fmt.Fprintf(r.out, "[%d] %s | Address (MAC/UUID): %s%s\n", i, name, device.Address.Value, marker)
	}
}

func (r *flowRunner) readLine() (string, error) {
	line, err := r.in.ReadString('\n')
	if err == nil {
		return line, nil
	}

	if err == io.EOF && strings.TrimSpace(line) != "" {
		return line, nil
	}

	return "", err
}
