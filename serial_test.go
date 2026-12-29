package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"
)

type fakePort struct {
	bytes.Buffer
	response string
	drained  bool
}

func (p *fakePort) Drain() error {
	p.drained = true
	return nil
}

func TestBroadcast(t *testing.T) {
	port := &fakePort{}
	_, err := exchange(port, request{"ka", 0, 1}, time.Second)
	if err != nil || !port.drained || port.String() != "ka 00 01\r" {
		t.Fatalf("broadcast: %q drained=%v err=%v", port.String(), port.drained, err)
	}
}

func (p *fakePort) SetReadTimeout(d time.Duration) error {
	if d <= 0 || d > time.Second {
		return io.ErrUnexpectedEOF
	}
	return nil
}

// Simulate one byte per read and the serial library's (0, nil) timeout.
func (p *fakePort) Read(buf []byte) (int, error) {
	if p.response == "" {
		return 0, nil
	}
	buf[0] = p.response[0]
	p.response = p.response[1:]
	return 1, nil
}

func TestExchange(t *testing.T) {
	for _, tc := range []struct {
		req        request
		frame, ack string
		want       byte
	}{
		{request{"ka", 1, 1}, "ka 01 01\r", "a 01 OK 01\r", 1},
		{request{"dx", 10, query}, "dx 0A FF\r", "x 0A OK 0F\r", 15},
		{request{"xb", 2, 0xE0}, "xb 02 E0\r", "b 02 OK E0\r", 0xE0},
	} {
		port := &fakePort{response: tc.ack}
		data, err := exchange(port, tc.req, time.Second)
		if err != nil || data != tc.want || port.String() != tc.frame {
			t.Errorf("%q: sent %q, received %02X, error %v", tc.frame, port.String(), data, err)
		}
	}
}

func TestBadResponse(t *testing.T) {
	for _, tc := range []struct{ ack, message string }{
		{"", "timeout"},
		{"h 01 OK", "timeout"},
		{"h 01 NG 01\r", "NG 01"},
		{"a 01 OK 32\r", "unexpected"},
		{"h 02 OK 32\r", "unexpected"},
		{"h 01 OK 3Z\r", "invalid"},
		{"h 01 OK32\r", "invalid"},
		{"h 01 OK 32!", "timeout"},
		{"h 01 OK 31\r", "echoed"},
		{"h 01 XX 32\r", "OK or NG"},
	} {
		port := &fakePort{response: tc.ack}
		_, err := exchange(port, request{"kh", 1, 50}, time.Second)
		if err == nil || !strings.Contains(err.Error(), tc.message) {
			t.Errorf("response %q: expected %q, got %v", tc.ack, tc.message, err)
		}
	}
}

func TestQueryNG(t *testing.T) {
	// The real monitor answers most FF status reads with "NG ff".
	port := &fakePort{response: "a 01 NG ff\r"}
	_, err := exchange(port, request{"ka", 1, query}, time.Second)
	if err == nil || !strings.Contains(err.Error(), "does not support status read") {
		t.Fatalf("query NG: got %v", err)
	}
}
