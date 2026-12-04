package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	return runWithCookieJar(cookiejar.New)
}

func runWithCookieJar(newJar func(*cookiejar.Options) (*cookiejar.Jar, error)) error {
	password := os.Getenv("PFSENSE_ACC_PASSWORD")
	source := os.Getenv("PFSENSE_RELAY_IP")
	base, err := url.Parse(os.Getenv("PFSENSE_GUI_URL"))
	if err != nil || base == nil || base.Scheme != "https" || base.Hostname() != "127.0.0.1" {
		return errors.New("PFSENSE_GUI_URL must be an HTTPS loopback URL")
	}
	if password == "" || net.ParseIP(source) == nil || net.ParseIP(source).To4() == nil {
		return errors.New("a disposable password and the relay IPv4 address are required")
	}
	jar, err := newJar(nil)
	if err != nil {
		return fmt.Errorf("create cookie jar: %w", err)
	}
	client := &http.Client{
		Timeout: 20 * time.Second,
		Jar:     jar,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if len(via) >= 5 || request.URL.Scheme != "https" || request.URL.Host != base.Host {
				return errors.New("GUI redirected outside the private loopback endpoint")
			}
			return nil
		},
		Transport: &http.Transport{TLSClientConfig: &tls.Config{ // The disposable appliance has a self-signed certificate.
			InsecureSkipVerify: true,
		}},
	}
	return bootstrapWithRetry(client, base, password, source, time.Sleep)
}
