// Command composition routes messages through ordinary configured senders.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/goforj/notification"
	"github.com/goforj/notification/notificationfake"
)

// run demonstrates opt-in routing without planners or background work.
func run() error {
	// snippet:start
	chat := notificationfake.New()
	push := notificationfake.New()
	sender := notification.Fanout(chat, push)
	message := notification.Message{
		Title: "Monitor down",
		Body:  "API health check failed.",
	}
	if err := sender.Send(context.Background(), message); err != nil {
		return err
	}
	fmt.Println("captured targets:", len(chat.Messages())+len(push.Messages()))
	// captured targets: 2

	chat.Respond(notification.ErrPermanent)
	backup := notification.Fallback(chat, push)
	if err := backup.Send(context.Background(), message); err != nil {
		return err
	}
	fmt.Println("backup captures:", len(push.Messages()))
	// backup captures: 2

	push.Respond(notification.NewDeliveryError("push", notification.Outcome{
		Status:     notification.Failed,
		RetryAfter: 30 * time.Second,
	}, notification.ErrThrottled))
	err := notification.New(push).Send(context.Background(), message)
	var failure *notification.DeliveryError
	if errors.As(err, &failure) {
		fmt.Println("retry advice:", failure.RetryAfter())
		// retry advice: 30s
	}

	push.Respond(notification.NewDeliveryError("push", notification.Outcome{
		Status: notification.Unknown,
	}, notification.ErrRetryable))
	err = notification.New(push).Send(context.Background(), message)
	if errors.Is(err, notification.ErrOutcomeUnknown) {
		fmt.Println("delivery uncertain: reconcile before retrying")
		// delivery uncertain: reconcile before retrying
	}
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
