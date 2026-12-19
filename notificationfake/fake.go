// Package notificationfake captures messages without contacting providers.
package notificationfake

import (
	"context"
	"sync"
	"testing"

	"goforj.dev/notification"
)

// Attempt pairs a valid message with the result returned by the fake.
type Attempt struct {
	Message notification.Message
	Err     error
}

// Fake is an isolated, concurrency-safe Sender that validates and captures messages.
// A successful capture makes no claim about provider acceptance or delivery.
type Fake struct {
	mu       sync.Mutex
	attempts []Attempt
	next     []error
	err      error
}

// New constructs an empty capture fake.
func New() *Fake {
	return &Fake{}
}

// Respond configures the fallback for valid sends after any queued results.
func (f *Fake) Respond(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// RespondNext queues one result for the next valid send. A nil result scripts success.
// Canceled or invalid calls leave the script untouched.
func (f *Fake) RespondNext(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.next = append(f.next, err)
}

// Send validates and captures a value copy without invoking a transport.
func (f *Fake) Send(ctx context.Context, message notification.Message) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := message.Validate(); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	err := f.err
	if len(f.next) > 0 {
		err = f.next[0]
		f.next[0] = nil
		f.next = f.next[1:]
	}
	f.attempts = append(f.attempts, Attempt{Message: message, Err: err})
	return err
}

// Messages returns independent captured values for deliberate fixture inspection.
func (f *Fake) Messages() []notification.Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.attempts) == 0 {
		return nil
	}
	messages := make([]notification.Message, 0, len(f.attempts))
	for _, attempt := range f.attempts {
		messages = append(messages, attempt.Message)
	}
	return messages
}

// Attempts returns an independent history in capture order. Errors retain their identity.
func (f *Fake) Attempts() []Attempt {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Attempt(nil), f.attempts...)
}

// RequireCount checks the number of valid attempts, including configured failures.
func (f *Fake) RequireCount(t testing.TB, want int) {
	t.Helper()
	f.mu.Lock()
	got := len(f.attempts)
	f.mu.Unlock()
	if got != want {
		t.Fatalf("notification: recorded %d attempts, want %d", got, want)
	}
}

// RequireRecorded checks title and body together without printing their contents.
func (f *Fake) RequireRecorded(t testing.TB, want notification.Message) {
	t.Helper()
	messages := f.Messages()
	for _, got := range messages {
		if got == want {
			return
		}
	}
	t.Fatalf("notification: no matching message in %d attempts", len(messages))
}
