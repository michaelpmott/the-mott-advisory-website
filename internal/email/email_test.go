package email

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestForwardEmailSend(t *testing.T) {
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, pass, _ := r.BasicAuth(); user != "secret" || pass != "" {
			t.Errorf("signed in as %q", user)
		}
		for field, want := range map[string]string{
			"from": "Me <hi@example.com>", "to": "you@example.org", "replyTo": "reply@example.com",
			"subject": "Hello", "text": "Line one\n\nA & B = 100%",
		} {
			if got := r.PostFormValue(field); got != want {
				t.Errorf("%s = %q, want %q", field, got, want)
			}
		}
		w.WriteHeader(status)
		w.Write([]byte("about you@example.org"))
	}))
	defer srv.Close()

	f, err := NewForwardEmail("Me <hi@example.com>", "secret")
	if err != nil {
		t.Fatal(err)
	}
	f.url = srv.URL
	m := Message{To: "you@example.org", ReplyTo: "reply@example.com", Subject: "Hello", Text: "Line one\n\nA & B = 100%"}
	if err := f.Send(context.Background(), m); err != nil {
		t.Errorf("send: %v", err)
	}

	status = http.StatusUnauthorized
	if err := f.Send(context.Background(), m); err == nil || strings.Contains(err.Error(), "you@") {
		t.Errorf("a refused send should return an error without the address, got %v", err)
	}
}

func TestNewForwardEmailRejectsBadAddress(t *testing.T) {
	if _, err := NewForwardEmail("not an address", "x"); err == nil {
		t.Error("want an error")
	}
}
