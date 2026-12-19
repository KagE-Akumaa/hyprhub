package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"hyprhub/internal/app"
)

func main() {

	application, err := app.NewApplication()

	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	application.Run(ctx)

}
