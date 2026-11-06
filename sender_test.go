package resend

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// TestSenderSends - the message goes to the API as JSON with the key as
// the bearer token; the subject is one line; an error answer is the
// send's error.
func TestSenderSends(t *testing.T) {
	var got struct {
		From, Subject, Text string
		To                  []string
	}
	var auth string
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(`{"message":"no"}`))
	}))
	defer srv.Close()
	s := NewSender("re_key", "Site <site@example.com>", time.Second)
	s.URL = srv.URL
	if err := s.SendPlain("user@example.com", "Hello\r\nthere", "Body"); err != nil {
		t.Fatal(err)
	}
	if auth != "Bearer re_key" || got.From != "Site <site@example.com>" || len(got.To) != 1 || got.To[0] != "user@example.com" || got.Subject != "Hello there" || got.Text != "Body" {
		t.Errorf("sent %+v with %q", got, auth)
	}
	status = http.StatusUnprocessableEntity
	if err := s.SendPlain("user@example.com", "s", "b"); err == nil || !strings.Contains(err.Error(), "422") {
		t.Errorf("an error answer: %v", err)
	}
}

// TestSenderChecks - no key or sender, or a recipient that isn't one bare
// address, sends nothing.
func TestSenderChecks(t *testing.T) {
	if err := NewSender("", "", time.Second).SendPlain("a@example.com", "s", "b"); err == nil {
		t.Error("sent without a key and a sender")
	}
	s := NewSender("k", "site@example.com", time.Second)
	s.URL = "http://127.0.0.1:1"
	for _, to := range []string{"a@example.com, b@example.com", "Bob <b@example.com>", "a@example.com\r\nBcc: c@example.com"} {
		if err := s.SendPlain(to, "s", "b"); !errors.Is(err, errBadAddress) {
			t.Errorf("%q: %v", to, err)
		}
	}
}

// TestTransport - the way of sending: the module's, its API key a
// required secret set by RESEND_API_KEY, its sender from the saved key.
func TestTransport(t *testing.T) {
	tr := Transport()
	if tr.Name != "resend" || tr.Module != "resend" || len(tr.Fields) != 1 {
		t.Fatalf("%+v", tr)
	}
	if f := tr.Fields[0]; f.Name != SettingAPIKey || !f.Secret || !f.Required || f.Env != "RESEND_API_KEY" {
		t.Errorf("the key's field: %+v", f)
	}
	sender, err := tr.New(map[string]string{SettingAPIKey: "re_key"}, "site@example.com", time.Second)
	if s, ok := sender.(*Sender); err != nil || !ok || s.APIKey != "re_key" || s.FromAddress != "site@example.com" || s.HTTPClient.Timeout != time.Second {
		t.Errorf("%+v %v", sender, err)
	}
}
