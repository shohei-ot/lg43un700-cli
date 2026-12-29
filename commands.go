package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Each index is the wire value. Empty entries are undefined. A nil slice
// denotes a decimal level (0..100), encoded as a single hex byte on the wire.
type command struct {
	name   string
	code   string
	values []string
}

var (
	offOn     = []string{"off", "on"}
	onOff     = []string{"on", "off"}
	inputs    = []string{0x90: "hdmi1", "hdmi2", "hdmi3", "hdmi4", 0xC0: "displayport", 0xE0: "usb-c"}
	subAspect = []string{"full", "original"}
)

var commands = []command{
	{"power", "ka", offOn},
	{"screen-mute", "kd", offOn},
	{"input-main", "xb", inputs},
	{"input-sub", "xc", inputs},
	{"input-sub2", "xd", inputs},
	{"input-sub3", "xe", inputs},
	{"aspect-main", "xf", []string{"full", "original", "just-scan", "cinema1", "cinema2"}},
	{"aspect-sub", "xg", subAspect},
	{"aspect-sub2", "xh", subAspect},
	{"aspect-sub3", "xi", subAspect},
	{"pbp-pip", "kn", []string{"off", "pbp", "pbp2", 5: "pip-left-bottom", "pip-right-bottom", "pbp-lb", "pbp-rb", 0x0C: "pbp-4p"}},
	{"pip-size", "kp", []string{"small", "medium", "large"}},
	{"swap", "ma", []string{1: "main-sub"}},
	{"picture-mode", "dx", []string{
		"custom", "vivid", "reader", "cinema", "srgb", "adobe", "dci-p3", "rec2020",
		"fps1", "fps2", "rts", "gamer", "ebu", "rec709", "smpte-c", "hdr-effect",
		"color-weakness", "mono", "dicom", "calibration1", "calibration2", "hdr-standard",
	}},
	{"brightness", "kh", nil},
	{"contrast", "kg", nil},
	{"sharpness", "kk", nil},
	{"brightness-stabilization", "mb", offOn},
	{"super-resolution", "mc", []string{"high", "middle", "low", "off"}},
	{"black-level", "md", []string{"high", "low"}},
	{"hdmi-deep-color", "me", onOff},
	{"dfc", "mf", onOff},
	{"response-time", "mg", []string{"faster", "fast", "normal", 4: "off"}},
	{"black-stabilizer", "mh", nil},
	{"uniformity", "mi", onOff},
	{"gamma", "mj", []string{"mode4", "mode1", "mode2", "mode3"}},
	{"color-temperature", "ku", []string{"manual", "custom", "warm", "medium", "cool"}},
	{"red", "jw", nil},
	{"green", "jy", nil},
	{"blue", "jz", nil},
	{"language", "fi", []string{
		"english", "german", "french", "spanish", "italian", "swedish", "finnish",
		"portuguese", "brazilian-portuguese", "polish", "russian", "greek", "ukrainian",
		"chinese", "traditional-chinese", "japanese", "korean",
	}},
	{"smart-energy-saving", "mk", []string{"high", "low", "off"}},
	{"auto-standby", "mn", onOff},
	{"displayport-version", "mo", []string{"1.2-00", "1.2-01", "1.4"}},
	{"osd-lock", "km", offOn},
	{"reset", "fk", []string{"picture-mode", "osd"}},
	{"volume-mute", "ke", onOff},
	{"volume", "kf", nil},
}

func lookup(name string) (command, error) {
	for _, c := range commands {
		if c.name == name {
			return c, nil
		}
	}
	return command{}, fmt.Errorf("unknown command %q (see 'lg43un700 list')", name)
}

func (c command) readable() bool {
	return c.name != "swap" && c.name != "reset"
}

func (c command) options() string {
	if c.values == nil {
		return "0..100"
	}
	var names []string
	for _, v := range c.values {
		if v != "" {
			names = append(names, v)
		}
	}
	return strings.Join(names, " | ")
}

func (c command) encode(value string) (byte, error) {
	if c.values == nil {
		n, err := strconv.ParseUint(value, 10, 8)
		if err == nil && n <= 100 {
			return byte(n), nil
		}
	} else {
		for i, v := range c.values {
			if v != "" && v == value {
				return byte(i), nil
			}
		}
	}
	return 0, fmt.Errorf("invalid %s value %q (expected %s)", c.name, value, c.options())
}

func (c command) decode(data byte) string {
	if c.values == nil && data <= 100 {
		return strconv.Itoa(int(data))
	}
	if int(data) < len(c.values) && c.values[data] != "" {
		return c.values[data]
	}
	return fmt.Sprintf("0x%02X", data)
}
