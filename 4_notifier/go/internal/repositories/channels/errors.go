package channels

import (
	"errors"
	"time"
)

// When a channel does not say how long to wait, or for a network error
const DefaultRetryDelay = 30 * time.Second

// Never ask NATS to wait longer than this before sending a message again
const MaxRetryDelay = 120 * time.Second

// RetryableError
// The channel cannot take the notification now, but may later: overloaded (HTTP 429), unavailable (5xx, SMTP 4xx),
// unreachable (network error). Delay is how long the channel asked to wait.
type RetryableError struct {
	Delay time.Duration
	Err   error
}

func (e *RetryableError) Error() string { return e.Err.Error() }
func (e *RetryableError) Unwrap() error { return e.Err }

// PermanentError
// The channel refused for good: deleted webhook, invalid address, bot blocked... Retrying will not change anything.
type PermanentError struct {
	Err error
}

func (e *PermanentError) Error() string { return e.Err.Error() }
func (e *PermanentError) Unwrap() error { return e.Err }

// Retryable wraps err as a retryable error. The delay is bounded to [1s, MaxRetryDelay], DefaultRetryDelay if unknown (<= 0).
func Retryable(delay time.Duration, err error) error {
	if delay <= 0 {
		delay = DefaultRetryDelay
	}
	if delay < time.Second {
		delay = time.Second
	}
	if delay > MaxRetryDelay {
		delay = MaxRetryDelay
	}
	return &RetryableError{Delay: delay, Err: err}
}

func Permanent(err error) error {
	return &PermanentError{Err: err}
}

// IsPermanent tells whether err (or an error it wraps) is a PermanentError
func IsPermanent(err error) bool {
	var permanent *PermanentError
	return errors.As(err, &permanent)
}

// RetryDelay returns the delay asked by the channel. Any error that is not permanent is considered retryable:
// an unexpected error is more likely temporary, and NATS bounds the attempts with MaxDeliver anyway.
func RetryDelay(err error) time.Duration {
	var retryable *RetryableError
	if errors.As(err, &retryable) {
		return retryable.Delay
	}
	return DefaultRetryDelay
}
