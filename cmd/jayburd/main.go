// jayburd operates the authenticated owner API without a browser UI or database login.
package main

import (
	"context"
	"fmt"
	"github.com/justin-napolitano/jayburd-bookkeeping/internal/ownercli"
	"golang.org/x/term"
	"os"
)

func main() {
	prompt := func(label string) (string, error) {
		terminal, e := os.OpenFile("/dev/tty", os.O_RDWR, 0)
		if e != nil {
			return "", fmt.Errorf("interactive terminal required")
		}
		defer terminal.Close()
		if !term.IsTerminal(int(terminal.Fd())) {
			return "", fmt.Errorf("interactive terminal required")
		}
		fmt.Fprint(terminal, label)
		b, e := term.ReadPassword(int(terminal.Fd()))
		fmt.Fprintln(terminal)
		if e != nil {
			return "", fmt.Errorf("input unavailable")
		}
		v := string(b)
		clear(b)
		return v, nil
	}
	if e := ownercli.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr, prompt); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
