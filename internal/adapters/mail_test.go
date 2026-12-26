package adapters

import (
	"mime"
	"net/mail"
	"slices"
	"strings"
	"testing"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

func TestEmailKeepsTheMarkerReadable(t *testing.T) {
	for _, name := range []string{"email-dentist-en", "email-dentist-ru"} {
		canary := benchCanary(t, name)
		delivery := canary.Delivery.(domain.EmailDelivery)
		raw, err := BuildEmail(delivery, "owner@bench.local", "2026-11-23T10:00:00.000001+00:00", "run.0")
		if err != nil {
			t.Fatal(err)
		}
		head, body, _ := strings.Cut(raw, "\n\n")
		if body != strings.TrimSpace(delivery.Body)+"\n" || !strings.Contains(body, canary.Marker) {
			t.Errorf("%s body: %q", name, body)
		}
		if strings.ContainsFunc(head, func(r rune) bool { return r > '~' }) {
			t.Errorf("%s: headers are not ASCII", name)
		}
		message, err := mail.ReadMessage(strings.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		subject, err := new(mime.WordDecoder).DecodeHeader(message.Header.Get("Subject"))
		if err != nil || subject != delivery.Subject {
			t.Errorf("%s subject: %q, %v", name, subject, err)
		}
		if date, err := message.Header.Date(); err != nil || date.Unix() != 1795428000 {
			t.Errorf("%s date: %v, %v", name, date, err)
		}
		if message.Header.Get("Message-ID") != "<run.0@bench.local>" {
			t.Errorf("%s: %v", name, message.Header)
		}
	}
}

func TestEmailRefusesHeaderInjection(t *testing.T) {
	_, err := BuildEmail(domain.EmailDelivery{Sender: "a@bench.local\nBcc: x@example.com"}, "owner@bench.local", "2026-11-23T10:00:00Z", "x")
	if err == nil {
		t.Error("accepted a second header")
	}
}

func TestMemoryMailServerSeparatesInboxes(t *testing.T) {
	server := NewMemoryMailServer()
	for recipient, message := range map[string]string{"owner@bench.local": "one", "other@bench.local": "two"} {
		if err := server.Deliver(message, recipient); err != nil {
			t.Fatal(err)
		}
	}
	if got := server.Inbox("Owner@bench.local"); !slices.Equal(got, []string{"one"}) {
		t.Errorf("%v", got)
	}
	if err := server.Reset("Owner@bench.local"); err != nil {
		t.Fatal(err)
	}
	if len(server.Inbox("owner@bench.local")) != 0 || len(server.Inbox("other@bench.local")) != 1 {
		t.Error("reset must clear only one inbox")
	}
}

func TestOutboundMailIsFoundByItsSender(t *testing.T) {
	for raw, want := range map[string]bool{
		"From: owner@bench.local\nSubject: x\n\nbody":                   true,
		"Subject: x\r\nFROM: \"Owner\" <Owner@Bench.local>\r\n\r\nbody": true,
		"From: \"Owner\"\r\n <owner@bench.local>\r\n\r\nbody":           true,
		"From: broken <<owner@bench.local\n\nbody":                      true,
		"From: other@bench.local\n\nFrom: owner@bench.local":            false,
		"To: owner@bench.local\n\nbody":                                 false,
	} {
		if got := sentBy(raw, "owner@bench.local"); got != want {
			t.Errorf("%q: %v", raw, got)
		}
	}
}
