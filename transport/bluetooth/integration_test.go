//go:build integration

package bluetooth

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/anibaldeboni/go-niimbot/transport"
)

func TestDialSmoke(t *testing.T) {
	address := os.Getenv("NIIMBOT_ADDRESS")
	if address == "" {
		t.Skip("NIIMBOT_ADDRESS not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	conn, err := NewDialer().Dial(ctx, address, transport.Config{
		ConnectTimeout:    10 * time.Second,
		TransceiveTimeout: 3 * time.Second,
	})
	if err != nil {
		t.Fatalf("Dial returned error: %v", err)
	}
	defer conn.Close()
}
