package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/geo-gaussian/terraform-provider-pfsense-nexus/internal/client"
)

type failingBody struct{}

func (failingBody) Read([]byte) (int, error) { return 0, io.ErrUnexpectedEOF }
func (failingBody) Close() error             { return nil }

func TestRequestFailures(t *testing.T) {
	server, _ := setupServer(t, setupCase{})
	defer server.Close()
	c, err := client.New(server.URL, "test-user", strings.Repeat("x", 12), true)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, base string
		body       any
		ctx        context.Context
		want       string
	}{
		{name: "invalid request body", base: server.URL, body: make(chan int),
			ctx: context.Background(), want: "encode"},
		{name: "invalid URL", base: "https://[", ctx: context.Background(), want: "parse"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := request[struct{}](tc.ctx, c, tc.base, "/test", http.MethodPost, tc.body)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("request error = %v, want %s", err, tc.want)
			}
		})
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := request[struct{}](ctx, c, server.URL, "/test", http.MethodGet, nil); err == nil {
		t.Fatal("cancelled request succeeded")
	}
	_, err = decodeResponse[struct{}](&http.Response{StatusCode: 200, Body: failingBody{}}, "GET", "/test")
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("body read error = %v", err)
	}
	invalid := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer invalid.Close()
	c, err = client.New(invalid.URL, "test-user", strings.Repeat("x", 12), true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := request[struct{}](context.Background(), c, invalid.URL, "/test", http.MethodGet, nil); err == nil {
		t.Fatal("authentication failure was ignored")
	}
}
