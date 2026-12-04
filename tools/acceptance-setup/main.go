package main

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"time"

	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/client"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	base, err := url.Parse(os.Getenv("PFSENSE_ACC_URL"))
	if os.Getenv("PFSENSE_ACC_DISPOSABLE") != "1" || err != nil || base.Scheme != "https" ||
		base.Hostname() != "127.0.0.1" {
		return fmt.Errorf("acceptance setup requires a disposable appliance through an HTTPS loopback tunnel")
	}
	c, err := client.New(base.String(), os.Getenv("PFSENSE_ACC_USERNAME"), os.Getenv("PFSENSE_ACC_PASSWORD"), true)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	return setup(ctx, c, base.String(), pause)
}

func pause(ctx context.Context) error {
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
