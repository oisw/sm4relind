package main

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"github.com/oisw/sm4relind"
)

func help() error {
	fmt.Fprintf(os.Stderr, "Usage: '%s read' or '%s write <hexbyte>\n", os.Args[0], os.Args[0])
	return nil
}

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})))

	if len(os.Args) < 2 || len(os.Args) > 3 {
		help()
		return
	}

	var d *sm4relind.Device

	var action func() error

	switch len(os.Args) {
	case 2:
		if os.Args[1] == "read" {
			action = func() error { return actionReadValue(d) }
		}
	case 3:
		if os.Args[1] == "write" {
			action = func() error { return actionWriteValue(d, os.Args[2]) }
		}
	}

	d, err := sm4relind.NewDevice(0, sm4relind.WithLogger(slog.Default()))
	if err != nil {
		slog.Error("init failed", err)
		os.Exit(1)
	}
	defer d.Close()

	err = action()
	if err != nil {
		slog.Error("action failed", err)
		os.Exit(1)
	}

}

func actionReadValue(d *sm4relind.Device) error {

	state, err := d.Read()
	if err != nil {
		return err
	}
	fmt.Printf("Relay state value: %#02x\n", state)
	return nil
}

func actionWriteValue(d *sm4relind.Device, value string) error {

	if strings.HasPrefix(strings.ToLower(value), "0x") {
		value = value[2:]
	}
	v, err := strconv.ParseInt(value, 16, 8)
	if err != nil {
		return fmt.Errorf("option parsing %q failed: %w", value, err)
	}

	return d.Write(byte(v))
}
