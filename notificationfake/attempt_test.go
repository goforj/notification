package notificationfake

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"goforj.dev/notification"
)

// diagnosis captures fatal assertions without ending the parent test.
type diagnosis struct {
	testing.TB
	message string
}

// Fatalf preserves the diagnostic for the enclosing test.
func (d *diagnosis) Fatalf(format string, args ...any) { d.message = fmt.Sprintf(format, args...) }

// TestScriptedAttempts separates a failed attempt, recovery and the configured fallback.
func TestScriptedAttempts(t *testing.T) {
	f := New()
	offline, fallback := errors.New("offline"), errors.New("fallback")
	f.RespondNext(offline)
	f.RespondNext(nil)
	f.Respond(fallback)
	msg := notification.Message{Title: "private", Body: "secret"}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := f.Send(ctx, msg); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := f.Send(nil, notification.Message{}); err == nil {
		t.Fatal("accepted empty message")
	}
	f.RequireCount(t, 0)
	for i, want := range []error{offline, nil, fallback} {
		if err := f.Send(t.Context(), msg); !errors.Is(err, want) {
			t.Fatalf("send %d: %v", i, err)
		}
		got := f.Attempts()
		if got[i].Message != msg || !errors.Is(got[i].Err, want) {
			t.Fatal("wrong result")
		}
		got[i] = Attempt{}
		if f.Attempts()[i].Message != msg {
			t.Fatal("history aliased")
		}
	}
	f.RequireCount(t, 3)
	f.RequireRecorded(t, msg)
	d := &diagnosis{TB: t}
	f.RequireCount(d, 2)
	if !strings.Contains(d.message, "3 attempts, want 2") {
		t.Fatal(d.message)
	}
	f.RequireRecorded(d, notification.Message{Title: "private", Body: "different"})
	if !strings.Contains(d.message, "no matching message") || strings.Contains(d.message, "private") || strings.Contains(d.message, "secret") {
		t.Fatal(d.message)
	}
}

// TestConcurrentAttempts ensures exactly one caller consumes each queued result.
func TestConcurrentAttempts(t *testing.T) {
	f := New()
	f.RespondNext(errors.New("once"))
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = f.Send(t.Context(), notification.Message{Body: "queued"})
			_ = f.Attempts()
		}()
	}
	wg.Wait()
	f.RequireCount(t, 20)
	for i, attempt := range f.Attempts() {
		if (attempt.Err != nil) != (i == 0) {
			t.Fatal("wrong attempt order")
		}
	}
}

// TestEmptyHistory preserves the original nil snapshot before any send.
func TestEmptyHistory(t *testing.T) {
	f := New()
	if f.Messages() != nil || f.Attempts() != nil {
		t.Fatal("expected nil history")
	}
}
