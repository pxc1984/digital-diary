package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	// CalDAV servers reference IANA timezone ids in iCalendar data; embed the
	// timezone database because the distroless image ships no zoneinfo.
	_ "time/tzdata"

	"github.com/pxc1984/digital-diary/backend/cmd"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	return cmd.NewMainApp().Run(ctx, os.Args)
}
