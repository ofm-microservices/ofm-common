package resilience

import "context"

// CommitAfterDeadLetter acknowledges a source record only after its dead-letter
// record has been published successfully. Keeping the source offset uncommitted
// when publishing fails allows the consumer to retry without losing the record.
func CommitAfterDeadLetter(ctx context.Context, publish func(context.Context) error, commit func(context.Context) error) error {
	if publish == nil || commit == nil {
		return ErrKafkaDeadLetterCallbackMissing
	}
	if err := publish(ctx); err != nil {
		return err
	}
	return commit(ctx)
}
