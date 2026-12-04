package main

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type failingBody struct {
	err error
}

func (b failingBody) Read([]byte) (int, error) { return 0, b.err }
func (b failingBody) Close() error             { return nil }

func TestRequestReportsTransportAndBodyFailures(t *testing.T) {
	base, err := url.Parse("https://example.invalid")
	if err != nil {
		t.Fatal(err)
	}
	failure := errors.New("connection interrupted")
	for _, tt := range []struct {
		name string
		body io.ReadCloser
		want string
	}{
		{"transport", nil, "request GUI"},
		{"response body", failingBody{err: failure}, "parse GUI"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := &http.Client{Transport: roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				if tt.body == nil {
					return nil, failure
				}
				return &http.Response{StatusCode: http.StatusOK, Body: tt.body, Header: http.Header{}, Request: req}, nil
			})}
			_, err := request(client, base, "/settings", nil)
			if !errors.Is(err, failure) || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("got %v, want wrapped %q error", err, tt.want)
			}
		})
	}
}
