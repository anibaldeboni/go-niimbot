package discovery

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/anibaldeboni/go-niimbot/transport"
)

func mustAddress(t *testing.T, raw string) transport.Address {
	t.Helper()
	addr, err := transport.ParseAddress(raw)
	if err != nil {
		t.Fatalf("ParseAddress(%q) error: %v", raw, err)
	}
	return addr
}

func TestDedupByAddressKeepsFirstOccurrence(t *testing.T) {
	in := []Device{
		{Name: "Niimbot D110", Address: mustAddress(t, "AA:BB:CC:DD:EE:FF")},
		{Name: "Renamed", Address: mustAddress(t, "AA:BB:CC:DD:EE:FF")},
		{Name: "Headset", Address: mustAddress(t, "11:22:33:44:55:66")},
	}

	got := DedupByAddress(in)
	if len(got) != 2 {
		t.Fatalf("DedupByAddress len = %d, want 2", len(got))
	}
	if got[0].Name != "Niimbot D110" {
		t.Fatalf("first device name = %q, want %q", got[0].Name, "Niimbot D110")
	}
}

func TestDedupByAddressDefaultsEmptyNamesToUnknown(t *testing.T) {
	in := []Device{{Name: "   ", Address: mustAddress(t, "AA:BB:CC:DD:EE:FF")}, {Name: "", Address: mustAddress(t, "11:22:33:44:55:66")}}
	got := DedupByAddress(in)

	if got[0].Name != "unknown" {
		t.Fatalf("first name = %q, want unknown", got[0].Name)
	}
	if got[1].Name != "unknown" {
		t.Fatalf("second name = %q, want unknown", got[1].Name)
	}
}

func TestMarkCandidates(t *testing.T) {
	out := MarkCandidates([]Device{
		{Name: "Niimbot D110", Address: mustAddress(t, "AA:BB:CC:DD:EE:FF")},
		{Name: "D110 Printer", Address: mustAddress(t, "11:22:33:44:55:66")},
		{Name: "Keyboard", Address: mustAddress(t, "22:33:44:55:66:77")},
	})

	if !out[0].Candidate {
		t.Fatal("expected first device as candidate")
	}
	if !out[1].Candidate {
		t.Fatal("expected second device as candidate")
	}
	if out[2].Candidate {
		t.Fatal("expected third device as non-candidate")
	}
}

func TestBluetoothScannerRequiresAdapter(t *testing.T) {
	var scanner *BluetoothScanner
	if _, err := scanner.Scan(context.Background(), 10*time.Millisecond); err == nil {
		t.Fatal("expected error for nil scanner")
	}

	scanner = &BluetoothScanner{}
	if _, err := scanner.Scan(context.Background(), 10*time.Millisecond); err == nil {
		t.Fatal("expected error for missing adapter")
	}
}

func TestBluetoothScannerScanDedupAndMarkCandidates(t *testing.T) {
	fake := newFakeScannerAdapter(
		[]fakeResult{
			{name: "Niimbot D110", mac: "AA:BB:CC:DD:EE:FF"},
			{name: "", mac: "11:22:33:44:55:66"},
			{name: "Other Name", mac: "AA:BB:CC:DD:EE:FF"},
		},
		nil,
	)

	scanner := &BluetoothScanner{adapterImpl: fake}
	got, err := scanner.Scan(context.Background(), 15*time.Millisecond)
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].Address.Value != "AA:BB:CC:DD:EE:FF" || got[0].Name != "Niimbot D110" || !got[0].Candidate {
		t.Fatalf("first device = %#v, unexpected", got[0])
	}
	if got[1].Address.Value != "11:22:33:44:55:66" || got[1].Name != "unknown" || got[1].Candidate {
		t.Fatalf("second device = %#v, unexpected", got[1])
	}
	if fake.enableCalls != 1 {
		t.Fatalf("Enable calls = %d, want 1", fake.enableCalls)
	}
}

func TestBluetoothScannerSkipsInvalidIdentifiers(t *testing.T) {
	fake := newFakeScannerAdapter(
		[]fakeResult{
			{name: "invalid", mac: "not-an-address"},
			{name: "Niimbot", mac: "0cba2dd2-4212-c210-9e05-7a96a22967a7"},
		},
		nil,
	)

	scanner := &BluetoothScanner{adapterImpl: fake}
	got, err := scanner.Scan(context.Background(), 15*time.Millisecond)
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d, want 1", len(got))
	}
	if got[0].Address.Kind != transport.AddressKindUUID {
		t.Fatalf("kind = %q, want uuid", got[0].Address.Kind)
	}
}

func TestBluetoothScannerStopsOnTimeout(t *testing.T) {
	fake := newFakeScannerAdapter([]fakeResult{{name: "Niimbot", mac: "AA:BB:CC:DD:EE:FF"}}, nil)
	fake.blockUntilStop = true

	scanner := &BluetoothScanner{adapterImpl: fake}
	got, err := scanner.Scan(context.Background(), 20*time.Millisecond)
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d, want 1", len(got))
	}
	if fake.stopCalls != 1 {
		t.Fatalf("StopScan calls = %d, want 1", fake.stopCalls)
	}
}

func TestBluetoothScannerReturnsScanErrorWhenNotCanceled(t *testing.T) {
	fake := newFakeScannerAdapter(nil, errors.New("scan failed"))
	scanner := &BluetoothScanner{adapterImpl: fake}

	if _, err := scanner.Scan(context.Background(), 100*time.Millisecond); err == nil {
		t.Fatal("expected scan error")
	}
}

type fakeResult struct {
	name string
	mac  string
}

func (r fakeResult) LocalName() string {
	return r.name
}

func (r fakeResult) AddressString() string {
	return r.mac
}

type fakeScannerAdapter struct {
	mu             sync.Mutex
	results        []fakeResult
	scanErr        error
	blockUntilStop bool

	enableCalls int
	stopCalls   int
	stopCh      chan struct{}
}

func newFakeScannerAdapter(results []fakeResult, scanErr error) *fakeScannerAdapter {
	return &fakeScannerAdapter{results: results, scanErr: scanErr, stopCh: make(chan struct{})}
}

func (f *fakeScannerAdapter) Enable() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.enableCalls++
	return nil
}

func (f *fakeScannerAdapter) Scan(cb func(scanResult)) error {
	for _, result := range f.results {
		cb(result)
	}
	if f.scanErr != nil {
		return f.scanErr
	}
	if f.blockUntilStop {
		<-f.stopCh
	}
	return nil
}

func (f *fakeScannerAdapter) StopScan() error {
	f.mu.Lock()
	f.stopCalls++
	f.mu.Unlock()

	select {
	case <-f.stopCh:
	default:
		close(f.stopCh)
	}
	return nil
}
