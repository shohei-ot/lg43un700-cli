package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"time"

	"go.bug.st/serial"
)

const query byte = 0xFF

type request struct {
	code string
	id   int
	data byte
}

func (r request) frame() string {
	return fmt.Sprintf("%s %02X %02X\r", r.code, r.id, r.data)
}

func send(path string, r request, timeout time.Duration) (byte, error) {
	port, err := serial.Open(path, &serial.Mode{
		BaudRate: 9600, DataBits: 8, Parity: serial.NoParity, StopBits: serial.OneStopBit,
	})
	if err != nil {
		return 0, fmt.Errorf("open %s: %w", path, err)
	}
	defer port.Close()
	if err := port.ResetInputBuffer(); err != nil {
		return 0, fmt.Errorf("clear input: %w", err)
	}
	return exchange(port, r, timeout)
}

type connection interface {
	io.ReadWriter
	Drain() error
	SetReadTimeout(time.Duration) error
}

func exchange(port connection, r request, timeout time.Duration) (byte, error) {
	frame := r.frame()
	n, err := io.WriteString(port, frame)
	if err != nil {
		return 0, fmt.Errorf("send %s: %w", r.code, err)
	}
	if n != len(frame) {
		return 0, io.ErrShortWrite
	}
	// A single ACK cannot confirm a broadcast on behalf of all monitors.
	if r.id == 0 {
		return 0, port.Drain()
	}

	// The real 43UN700T-B terminates its ACK with CR, e.g. "a 01 OK 01\r".
	// Read until the CR arrives instead of assuming a fixed length.
	var buf []byte
	deadline := time.Now().Add(timeout)
	for !bytes.Contains(buf, []byte("\r")) {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			break
		}
		if err := port.SetReadTimeout(remaining); err != nil {
			return 0, fmt.Errorf("set read timeout: %w", err)
		}
		chunk := make([]byte, 64)
		n, err := port.Read(chunk)
		if n > 0 {
			buf = append(buf, chunk[:n]...)
		}
		if err != nil {
			if bytes.Contains(buf, []byte("\r")) {
				break
			}
			return 0, fmt.Errorf("read response: %w", err)
		}
		if n == 0 {
			break
		}
		if len(buf) > 128 {
			break
		}
	}
	idx := bytes.IndexByte(buf, '\r')
	if idx < 0 {
		return 0, fmt.Errorf("response timeout after %s (received %q)", timeout, buf)
	}
	return r.parseACK(string(buf[:idx]))
}

func (r request) parseACK(ack string) (byte, error) {
	// Real format (CR already stripped): "a 01 OK 01" — the OK/NG token and
	// the data byte are space-separated, and hex may be lowercase ("ff").
	if len(ack) != 10 || ack[1] != ' ' || ack[4] != ' ' || ack[7] != ' ' {
		return 0, fmt.Errorf("invalid response: %q", ack)
	}
	id, err := strconv.ParseUint(ack[2:4], 16, 8)
	if err != nil || int(id) != r.id || ack[0] != r.code[1] {
		return 0, fmt.Errorf("unexpected response for %s (ID %d): %q", r.code, r.id, ack)
	}
	data, err := strconv.ParseUint(ack[8:10], 16, 8)
	if err != nil {
		return 0, fmt.Errorf("invalid response data: %q", ack)
	}
	switch ack[5:7] {
	case "NG":
		if r.data == query {
			return 0, fmt.Errorf("%s does not support status read (NG)", r.code)
		}
		return 0, fmt.Errorf("monitor rejected %s (ID %d, NG %02X)", r.code, r.id, data)
	case "OK":
		if r.data != query && byte(data) != r.data {
			return 0, fmt.Errorf("monitor echoed %02X, sent %02X", data, r.data)
		}
		return byte(data), nil
	default:
		return 0, errors.New("expected OK or NG in response")
	}
}
