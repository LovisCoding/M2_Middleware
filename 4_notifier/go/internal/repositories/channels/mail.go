package channels

import (
	"context"
	"errors"
	"fmt"
	"middleware/notifier/internal/models"
	"net/mail"
)

// Mail sends an email through SMTP (Mailpit in development).
type Mail struct {
	host string
	port string
	from string
}

func NewMail(host string, port string, from string) *Mail {
	return &Mail{host: host, port: port, from: from}
}

func (m *Mail) Name() string { return "mail" }

// ValidateTarget
// A bare email address: "Name <a@b.c>" is refused, the target is only the address.
func (m *Mail) ValidateTarget(target string) error {
	address, err := mail.ParseAddress(target)
	if err != nil || address.Address != target {
		return fmt.Errorf("mail target %q must be an email address: %w", target, models.ErrUnprocessableEntity)
	}
	return nil
}

func (m *Mail) Send(ctx context.Context, target string, notification Notification) error {
	return errors.New("mail: sending is not implemented yet")
}
