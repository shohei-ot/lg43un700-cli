package main

import (
	"strings"
	"testing"
)

func TestDryRun(t *testing.T) {
	for _, tc := range []struct{ args, want string }{
		{"set power on", `"ka 01 01\r"`},
		{"--id 10 get brightness", `"kh 0A FF\r"`},
		{"--id 0 set volume-mute on", `"ke 00 00\r"`},
		{"--id 08 set brightness 100", `"kh 08 64\r"`},
		{"set pbp-pip pbp-4p", `"kn 01 0C\r"`},
		{"set displayport-version 1.2-01", `"mo 01 01\r"`},
	} {
		var out strings.Builder
		err := run(strings.Fields("--dry-run "+tc.args), &out)
		if err != nil || out.String() != tc.want+"\n" {
			t.Errorf("%s: output %q, error %v", tc.args, out.String(), err)
		}
	}
}

func TestInvalidArguments(t *testing.T) {
	for _, args := range []string{
		"get power", // no port
		"--dry-run get swap", "--dry-run get reset", "--dry-run get unknown",
		"--dry-run --id 0 get volume", "--dry-run --id 11 set power on",
		"--dry-run --id -1 get power", "--dry-run --timeout 0 get power",
		"--dry-run set brightness -1", "--dry-run set volume 101",
		"--dry-run set volume 0x64", "--dry-run set input-main FF",
		"--dry-run set displayport-version 1.2", "--dry-run set power",
		"--dry-run set power on off", "--dry-run get brightness 1",
	} {
		var out strings.Builder
		if err := run(strings.Fields(args), &out); err == nil || out.Len() != 0 {
			t.Errorf("accepted invalid args %q", args)
		}
	}
}

func TestList(t *testing.T) {
	var out strings.Builder
	if err := run([]string{"list"}, &out); err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(out.String(), "\n"); n != 38 {
		t.Fatalf("listed %d commands, want 38", n)
	}
	for _, c := range commands {
		if strings.Contains(c.options(), " |  | ") {
			t.Errorf("empty choice for %s", c.name)
		}
	}
}
