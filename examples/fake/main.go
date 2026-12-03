// Command fake captures messages without contacting a provider.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/goforj/notification"
	"github.com/goforj/notification/notificationfake"
)

// run demonstrates testing application code through the Sender capability.
func run() error {
	// snippet:start
	fake := notificationfake.New()
	var sender notification.Sender = fake

	err := sender.Send(context.Background(), notification.Message{
		Title: "Ticket updated",
		Body:  "Ticket T-42 has a new owner.",
	})
	if err != nil {
		return err
	}
	fmt.Println("captured messages:", len(fake.Messages()))
	// captured messages: 1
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
