package channels

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"middleware/notifier/internal/models"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"
)

// SMTP 4xx answers do not give a delay: we choose one
const smtpRetryDelay = 60 * time.Second

// Mail sends an email through SMTP (Mailpit in development, no authentication).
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
	message, err := m.buildMessage(target, notification)
	if err != nil {
		return Permanent(fmt.Errorf("mail: cannot build the message: %w", err))
	}
	return classifySmtpError(m.deliver(ctx, target, message))
}

// deliver
// Same steps as smtp.SendMail, but the connection follows ctx: smtp.SendMail has no timeout,
// a stuck SMTP server would block the consumer forever.
func (m *Mail) deliver(ctx context.Context, target string, message []byte) error {
	var dialer net.Dialer
	connection, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(m.host, m.port))
	if err != nil {
		return err
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = connection.SetDeadline(deadline)
	}

	client, err := smtp.NewClient(connection, m.host)
	if err != nil {
		connection.Close()
		return err
	}
	defer client.Close()

	if err = client.Mail(m.from); err != nil {
		return err
	}
	if err = client.Rcpt(target); err != nil {
		return err
	}
	writer, err := client.Data()
	if err != nil {
		return err
	}
	if _, err = writer.Write(message); err != nil {
		return err
	}
	if err = writer.Close(); err != nil {
		return err
	}
	return client.Quit()
}

// classifySmtpError
// SMTP answers 4xx for a temporary problem (mailbox busy, server overloaded), 5xx for a definitive refusal.
// A network error (server down) is temporary.
func classifySmtpError(err error) error {
	if err == nil {
		return nil
	}
	var smtpError *textproto.Error
	if errors.As(err, &smtpError) {
		failure := fmt.Errorf("smtp answered %d: %s", smtpError.Code, smtpError.Msg)
		if smtpError.Code >= 400 && smtpError.Code < 500 {
			return Retryable(smtpRetryDelay, failure)
		}
		return Permanent(failure)
	}
	return Retryable(smtpRetryDelay, fmt.Errorf("smtp server unreachable: %w", err))
}

// buildMessage writes the headers and a plain text body, in UTF-8 (quoted-printable, safe for any server)
func (m *Mail) buildMessage(target string, notification Notification) ([]byte, error) {
	title := oneLine(notification.Title)
	if title == "" {
		title = "(untitled article)"
	}

	var message bytes.Buffer
	headers := []string{
		"From: " + m.from,
		"To: " + target,
		// oneLine + Q-encoding: a title cannot add a header (no line break), and accents are kept
		"Subject: " + mime.QEncoding.Encode("utf-8", "[Veille] "+title),
		"Date: " + time.Now().Format(time.RFC1123Z),
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Transfer-Encoding: quoted-printable",
	}
	message.WriteString(strings.Join(headers, "\r\n") + "\r\n\r\n")

	body := quotedprintable.NewWriter(&message)
	if _, err := body.Write([]byte(mailText(title, notification))); err != nil {
		return nil, err
	}
	if err := body.Close(); err != nil {
		return nil, err
	}
	return message.Bytes(), nil
}

func mailText(title string, notification Notification) string {
	lines := []string{title, ""}
	if author := authorLine(notification); author != "" {
		lines = append(lines, author, "")
	}
	if summary := strings.TrimSpace(notification.Summary); summary != "" {
		lines = append(lines, summary, "")
	}
	if notification.Url != "" {
		lines = append(lines, "Read the article: "+notification.Url, "")
	}
	if tags := tagsLine(notification); tags != "" {
		lines = append(lines, tags)
	}
	return strings.Join(lines, "\r\n")
}
