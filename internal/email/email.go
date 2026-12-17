// Package email sends plain-text email through Forward Email.
package email

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"
)

const endpoint = "https://api.forwardemail.net/v1/emails"

// Message is a plain-text email to one person.
type Message struct {
	To      string
	ReplyTo string
	Subject string
	Text    string
}

// Sender sends email.
type Sender interface {
	Send(ctx context.Context, m Message) error
}

// ForwardEmail sends through Forward Email's REST API, signing in with the
// account's API token.
type ForwardEmail struct {
	from   string
	token  string
	url    string
	client *http.Client
}

// NewForwardEmail returns a sender that uses an API token. from is an alias
// on the account's domain, with or without a display name.
func NewForwardEmail(from, token string) (*ForwardEmail, error) {
	if _, err := mail.ParseAddress(from); err != nil {
		// The parse error can quote the address, so it isn't included.
		return nil, fmt.Errorf("EMAIL_FROM isn't a valid email address")
	}
	return &ForwardEmail{
		from:   from,
		token:  token,
		url:    endpoint,
		client: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

// Send sends m. Its errors never include anyone's address, so they're safe to
// log.
func (f *ForwardEmail) Send(ctx context.Context, m Message) error {
	form := url.Values{
		"from":    {f.from},
		"to":      {m.To},
		"replyTo": {m.ReplyTo},
		"subject": {m.Subject},
		"text":    {m.Text},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, f.url, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	// The token is the username, with an empty password.
	req.SetBasicAuth(f.token, "")

	res, err := f.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	io.Copy(io.Discard, io.LimitReader(res.Body, 64<<10))
	if res.StatusCode < 200 || res.StatusCode > 299 {
		return fmt.Errorf("forward email returned %s", res.Status)
	}
	return nil
}
