package resilience

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestCommitAfterDeadLetterPublishesBeforeCommitting(t *testing.T) {
	var calls []string
	err := CommitAfterDeadLetter(context.Background(), func(context.Context) error {
		calls = append(calls, "publish")
		return nil
	}, func(context.Context) error {
		calls = append(calls, "commit")
		return nil
	})
	if err != nil {
		t.Fatalf("CommitAfterDeadLetter() error = %v", err)
	}
	if want := []string{"publish", "commit"}; !reflect.DeepEqual(calls, want) {
		t.Fatalf("call order = %v, want %v", calls, want)
	}
}

func TestCommitAfterDeadLetterDoesNotCommitIfPublishFails(t *testing.T) {
	wantErr := errors.New("kafka unavailable")
	committed := false
	err := CommitAfterDeadLetter(context.Background(), func(context.Context) error {
		return wantErr
	}, func(context.Context) error {
		committed = true
		return nil
	})
	if !errors.Is(err, wantErr) {
		t.Fatalf("CommitAfterDeadLetter() error = %v, want %v", err, wantErr)
	}
	if committed {
		t.Fatal("source offset committed although DLQ publish failed")
	}
}
