package resend

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"
)

// emailsURL - Resend's API sending an email
// (https://resend.com/docs/api-reference/emails/send-email).
const emailsURL = "https://api.resend.com/emails"

// errBadAddress - the recipient isn't one e-mail address.
var errBadAddress = errors.New("not an e-mail address")

// Sender sends plain text email through the Resend API.
type Sender struct {
	APIKey      string
	FromAddress string
	HTTPClient  *http.Client
	// URL - the API's address ("" - Resend's; tests).
	URL string
}

// NewSender - a sender with the API key; fromAddress must be one Resend
// allows (a verified domain's); timeout bounds a request.
func NewSender(apiKey, fromAddress string, timeout time.Duration) *Sender {
	return &Sender{APIKey: apiKey, FromAddress: fromAddress, HTTPClient: &http.Client{Timeout: timeout}}
}

// SendPlain sends a UTF-8 plain text email to one address.
func (s *Sender) SendPlain(to, subject, body string) error {
	if s.APIKey == "" || s.FromAddress == "" {
		return errors.New("resend: an API key and a sender address are required")
	}
	to, err := recipient(to)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(struct {
		From    string   `json:"from"`
		To      []string `json:"to"`
		Subject string   `json:"subject"`
		Text    string   `json:"text"`
	}{From: s.FromAddress, To: []string{to}, Subject: oneLine(subject), Text: body})
	if err != nil {
		return fmt.Errorf("resend: %w", err)
	}
	url := s.URL
	if url == "" {
		url = emailsURL
	}
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("resend: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+s.APIKey)
	req.Header.Set("Content-Type", "application/json")
	client := s.HTTPClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("resend: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("resend: %s: %s", resp.Status, strings.TrimSpace(string(b)))
	}
	return nil
}

// recipient - to as a bare address; an error for a list, a name with it,
// or anything with a line break.
func recipient(to string) (string, error) {
	a, err := mail.ParseAddress(to)
	if err != nil || a.Name != "" || a.Address != strings.TrimSpace(to) {
		return "", fmt.Errorf("%w: %q", errBadAddress, to)
	}
	return a.Address, nil
}

// oneLine - subject with its line breaks turned into spaces: a subject is
// one line.
func oneLine(subject string) string {
	return strings.Join(strings.FieldsFunc(subject, func(r rune) bool { return r == '\r' || r == '\n' }), " ")
}
