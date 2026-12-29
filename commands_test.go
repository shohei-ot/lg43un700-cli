package main

import (
	"strconv"
	"testing"
)

func TestSettings(t *testing.T) {
	for _, tc := range []struct {
		name, value, code string
		data              byte
	}{
		{"power", "on", "ka", 1},
		{"screen-mute", "on", "kd", 1},
		{"input-main", "hdmi1", "xb", 0x90},
		{"input-sub", "hdmi4", "xc", 0x93},
		{"input-sub2", "displayport", "xd", 0xC0},
		{"input-sub3", "usb-c", "xe", 0xE0},
		{"aspect-main", "cinema1", "xf", 3},
		{"aspect-main", "cinema2", "xf", 4},
		{"aspect-sub", "full", "xg", 0},
		{"aspect-sub2", "original", "xh", 1},
		{"aspect-sub3", "full", "xi", 0},
		{"pbp-pip", "pbp-4p", "kn", 0x0C},
		{"pip-size", "large", "kp", 2},
		{"swap", "main-sub", "ma", 1},
		{"picture-mode", "hdr-standard", "dx", 0x15},
		{"brightness", "50", "kh", 0x32},
		{"contrast", "64", "kg", 0x40},
		{"sharpness", "100", "kk", 0x64},
		{"brightness-stabilization", "on", "mb", 1},
		{"super-resolution", "off", "mc", 3},
		{"black-level", "high", "md", 0},
		{"hdmi-deep-color", "on", "me", 0},
		{"dfc", "on", "mf", 0},
		{"response-time", "off", "mg", 4},
		{"black-stabilizer", "90", "mh", 0x5A},
		{"uniformity", "on", "mi", 0},
		{"gamma", "mode4", "mj", 0},
		{"color-temperature", "cool", "ku", 4},
		{"red", "20", "jw", 0x14},
		{"green", "30", "jy", 0x1E},
		{"blue", "40", "jz", 0x28},
		{"language", "japanese", "fi", 0x0F},
		{"smart-energy-saving", "off", "mk", 2},
		{"auto-standby", "on", "mn", 0},
		{"displayport-version", "1.2-00", "mo", 0},
		{"displayport-version", "1.2-01", "mo", 1},
		{"displayport-version", "1.4", "mo", 2},
		{"osd-lock", "on", "km", 1},
		{"reset", "osd", "fk", 1},
		{"volume-mute", "on", "ke", 0},
		{"volume", "0", "kf", 0},
	} {
		c, err := lookup(tc.name)
		if err != nil || c.code != tc.code {
			t.Errorf("%s: expected %s, got %s (%v)", tc.name, tc.code, c.code, err)
			continue
		}
		data, err := c.encode(tc.value)
		if err != nil || data != tc.data {
			t.Errorf("%s %s: expected %02X, got %02X (%v)", tc.name, tc.value, tc.data, data, err)
		}
	}
}

func TestValueRoundTrips(t *testing.T) {
	for _, c := range commands {
		for i := range 256 {
			name := c.decode(byte(i))
			if c.values == nil && i <= 100 && name != strconv.Itoa(i) {
				t.Errorf("%s: expected %d, got %s", c.name, i, name)
			}
			data, err := c.encode(name)
			if len(name) >= 2 && name[:2] == "0x" {
				if err == nil {
					t.Errorf("%s: accepted undefined value %s", c.name, name)
				}
			} else if err != nil || int(data) != i {
				t.Errorf("%s %s: expected %02X, got %02X (%v)", c.name, name, i, data, err)
			}
		}
	}
}
