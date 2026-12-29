package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"go.bug.st/serial"
)

const usage = `LG 43UN700 RS-232C control

Usage:
  lg43un700 ports
  lg43un700 list [name]
  lg43un700 [options] get <name>
  lg43un700 [options] set <name> <value>

Options (before get/set):
  --port PATH     Serial device, required for transmission
  --id N          Monitor ID 1..10 (default 1), 0 broadcasts a set to all monitors
  --timeout D     Response timeout, e.g. 500ms or 3s (default 2s)
  --dry-run       Show the ASCII frame without opening the port

Examples:
  lg43un700 --dry-run set input-main hdmi2
  lg43un700 --port /dev/ttyUSB0 get brightness
`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "lg43un700:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("lg43un700", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	path := fs.String("port", "", "")
	idText := fs.String("id", "1", "")
	timeout := fs.Duration("timeout", 2*time.Second, "")
	dryRun := fs.Bool("dry-run", false, "")
	err := fs.Parse(args)
	if errors.Is(err, flag.ErrHelp) || (err == nil && fs.NArg() == 0) {
		fmt.Fprint(out, usage)
		return nil
	}
	if err != nil {
		return err
	}

	switch fs.Arg(0) {
	case "ports":
		if fs.NArg() != 1 {
			return errors.New("usage: lg43un700 ports")
		}
		ports, err := serial.GetPortsList()
		if err != nil {
			return err
		}
		for _, path := range ports {
			fmt.Fprintln(out, path)
		}
		return nil
	case "list":
		if fs.NArg() > 2 {
			return errors.New("usage: lg43un700 list [name]")
		}
		items := commands
		if fs.NArg() == 2 {
			c, err := lookup(fs.Arg(1))
			if err != nil {
				return err
			}
			items = []command{c}
		}
		for _, c := range items {
			mode := "get/set"
			if !c.readable() {
				mode = "set"
			}
			fmt.Fprintf(out, "%-25s %s  %-7s  %s\n", c.name, c.code, mode, c.options())
		}
		return nil
	case "get":
		if fs.NArg() != 2 {
			return errors.New("usage: lg43un700 [options] get <name>")
		}
	case "set":
		if fs.NArg() != 3 {
			return errors.New("usage: lg43un700 [options] set <name> <value>")
		}
	default:
		return fmt.Errorf("unknown operation %q (see --help)", fs.Arg(0))
	}

	id, err := strconv.ParseUint(*idText, 10, 8)
	if err != nil || id > 10 {
		return errors.New("--id must be a decimal number from 0 to 10")
	}
	if *timeout <= 0 {
		return errors.New("--timeout must be positive")
	}
	c, err := lookup(fs.Arg(1))
	if err != nil {
		return err
	}
	r := request{code: c.code, id: int(id), data: query}
	if fs.Arg(0) == "set" {
		r.data, err = c.encode(fs.Arg(2))
		if err != nil {
			return err
		}
	} else if id == 0 {
		return errors.New("broadcast (--id 0) is only available for set")
	} else if !c.readable() {
		return fmt.Errorf("%s is a set-only action", c.name)
	}
	if *dryRun {
		fmt.Fprintf(out, "%q\n", r.frame())
		return nil
	}
	if *path == "" {
		return errors.New("--port is required (see 'lg43un700 ports' or use --dry-run)")
	}
	data, err := send(*path, r, *timeout)
	if err != nil {
		return err
	}
	if id == 0 {
		fmt.Fprintln(out, "broadcast sent (unconfirmed)")
	} else {
		fmt.Fprintln(out, c.decode(data))
	}
	return nil
}
