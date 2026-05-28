package client

import (
	"testing"
	"time"

	"github.com/anibaldeboni/go-niimbot/transport"
)

func TestNewAppliesDefaults(t *testing.T) {
	c := New(Config{})

	cfg := c.Config()
	if cfg.RetryLimit != 3 {
		t.Fatalf("RetryLimit = %d, want 3", cfg.RetryLimit)
	}
	if cfg.ConnectTimeout != 5*time.Second {
		t.Fatalf("ConnectTimeout = %s, want 5s", cfg.ConnectTimeout)
	}
	if cfg.TransceiveTimeout != 3*time.Second {
		t.Fatalf("TransceiveTimeout = %s, want 3s", cfg.TransceiveTimeout)
	}
	if cfg.PollInterval != 500*time.Millisecond {
		t.Fatalf("PollInterval = %s, want 500ms", cfg.PollInterval)
	}
}

func TestNormalizeConfigPreservesExplicitValues(t *testing.T) {
	c := New(Config{
		RetryLimit:        7,
		ConnectTimeout:    8 * time.Second,
		TransceiveTimeout: 9 * time.Second,
		PollInterval:      250 * time.Millisecond,
	})

	cfg := c.Config()
	if cfg.RetryLimit != 7 || cfg.ConnectTimeout != 8*time.Second || cfg.TransceiveTimeout != 9*time.Second || cfg.PollInterval != 250*time.Millisecond {
		t.Fatalf("normalized config mismatch: %#v", cfg)
	}
}

func TestParseAddressExampleCanonicalUUID(t *testing.T) {
	addr, err := transport.ParseAddress("0cba2dd2-4212-c210-9e05-7a96a22967a7")
	if err != nil {
		t.Fatalf("ParseAddress error = %v", err)
	}
	if addr.Kind != transport.AddressKindUUID {
		t.Fatalf("kind = %q", addr.Kind)
	}
}
