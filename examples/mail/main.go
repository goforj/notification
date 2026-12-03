// Command mail composes a real GoForj Mail driver and a chat notification using local fixtures.
package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"

	"github.com/goforj/mail"
	"github.com/goforj/mail/mailresend"
	"github.com/goforj/notification"
	notificationmail "github.com/goforj/notification/driver/mail"
	"github.com/goforj/notification/driver/slack"
)

// run demonstrates one application-owned Mailer reused for notification composition.
func run() error {
	var emails, chats atomic.Int64
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/email" {
			emails.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"id":"email-42"}`)
			return
		}
		chats.Add(1)
		_, _ = io.WriteString(w, "ok")
	}))
	defer provider.Close()
	// snippet:start
	transport, err := mailresend.New(mailresend.Config{
		APIKey:     "local-fixture-key",
		Endpoint:   provider.URL + "/email",
		HTTPClient: provider.Client(),
	})
	if err != nil {
		return err
	}
	mailer := mail.New(transport, mail.WithDefaultFrom("sender@example.com", "Helpdesk"))
	email := notificationmail.New(mailer, "recipient@example.com")
	chat, err := slack.New(slack.Config{
		URL: provider.URL + "/slack",
		HTTP: notification.HTTPConfig{
			AllowPrivate: true,
		},
	})
	if err != nil {
		return err
	}
	defer chat.Close()
	sender := notification.Fanout(email, chat)
	err = sender.Send(context.Background(), notification.Message{
		Title: "Ticket updated",
		Body:  "Ticket T-42 has a new owner.",
	})
	if err != nil {
		return err
	}
	fmt.Println("accepted email and chat:", emails.Load(), chats.Load())
	// accepted email and chat: 1 1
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
