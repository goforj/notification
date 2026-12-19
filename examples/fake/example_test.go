package main

import (
	"errors"
	"testing"

	"goforj.dev/notification"
	"goforj.dev/notification/notificationfake"
)

// TestRetry checks that a retry sends the same notification after a temporary failure.
func TestRetry(t *testing.T) {
	// snippet:start
	fake := notificationfake.New()
	offline := errors.New("offline")
	fake.RespondNext(offline)
	message := notification.Message{Title: "Invoice", Body: "Your invoice is ready."}

	if err := fake.Send(t.Context(), message); !errors.Is(err, offline) {
		t.Fatalf("first send = %v, want offline", err)
	}
	if err := fake.Send(t.Context(), message); err != nil {
		t.Fatal(err)
	}

	fake.RequireCount(t, 2)
	fake.RequireRecorded(t, message)
	attempts := fake.Attempts()
	if !errors.Is(attempts[0].Err, offline) || attempts[1].Err != nil {
		t.Fatal("expected one failure followed by a successful retry")
	}
	// snippet:end
}
