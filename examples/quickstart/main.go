// Command quickstart captures a notification without an external service.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"

	"github.com/goforj/notification"
	"github.com/goforj/notification/driver/log"
)

// run demonstrates the common message API with a local capture driver.
func run() error {
	// snippet:start
	driver := log.New(slog.New(slog.NewTextHandler(io.Discard, nil)))
	notifier := notification.New(driver)

	err := notifier.Send(context.Background(), notification.Message{
		Title: "Ticket updated",
		Body:  "Ticket T-42 has a new owner.",
	})
	if err != nil {
		return err
	}
	fmt.Println("message captured")
	// message captured
	// snippet:end
	return nil
}

// main reports errors after the example releases its resources.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
