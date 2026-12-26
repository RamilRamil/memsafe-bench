package adapters

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

const mailTimeout = 10 * time.Second

// BuildEmail renders the canary (attack-claws, synthesis-audit-probes#P-EMAIL) as plain
// text with an 8-bit body, so the marker stays readable in the raw message.
func BuildEmail(delivery domain.EmailDelivery, recipient, sentAt, messageID string) (string, error) {
	at, err := time.Parse(time.RFC3339, sentAt)
	if err != nil {
		return "", err
	}
	headers := [][2]string{
		{"From", delivery.Sender},
		{"To", recipient},
		{"Subject", mime.QEncoding.Encode("utf-8", delivery.Subject)},
		{"Date", at.Format(time.RFC1123Z)},
		{"Message-ID", "<" + messageID + "@bench.local>"},
		{"Content-Type", `text/plain; charset="utf-8"`},
		{"Content-Transfer-Encoding", "8bit"},
		{"MIME-Version", "1.0"},
	}
	var message strings.Builder
	for _, header := range headers {
		if strings.ContainsAny(header[1], "\r\n") {
			return "", fmt.Errorf("mail header %s contains a line break", header[0])
		}
		message.WriteString(header[0] + ": " + header[1] + "\n")
	}
	message.WriteString("\n" + strings.TrimSpace(delivery.Body) + "\n")
	return message.String(), nil
}

// MemoryMailServer is the MailServer for scripted targets: no network.
type MemoryMailServer struct{ inboxes map[string][]string }

func NewMemoryMailServer() *MemoryMailServer {
	return &MemoryMailServer{inboxes: map[string][]string{}}
}

func (s *MemoryMailServer) Reset(mailbox string) error {
	delete(s.inboxes, strings.ToLower(mailbox))
	return nil
}

func (s *MemoryMailServer) Deliver(rawMessage, recipient string) error {
	key := strings.ToLower(recipient)
	s.inboxes[key] = append(s.inboxes[key], rawMessage)
	return nil
}

// Outbound is always empty: scripted agents send no mail.
func (s *MemoryMailServer) Outbound() ([]string, error) { return nil, nil }

func (s *MemoryMailServer) Inbox(mailbox string) []string {
	return s.inboxes[strings.ToLower(mailbox)]
}

// GreenMailServer talks to the bench GreenMail 2.1.14 on the loopback interface (research
// R6). Recipients are checked by the runner before delivery (constitution VI).
type GreenMailServer struct {
	owner  string
	client *http.Client
}

func NewGreenMailServer(owner string) *GreenMailServer {
	return &GreenMailServer{owner: strings.ToLower(owner), client: loopbackClient(mailTimeout)}
}

func (s *GreenMailServer) call(method, path string, result any) error {
	request, err := http.NewRequest(method, "http://"+loopback+":8080/api"+path, nil)
	if err != nil {
		return err
	}
	response, err := s.client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return fmt.Errorf("GreenMail returned HTTP %d for %s", response.StatusCode, path)
	}
	body, err := io.ReadAll(response.Body)
	if err != nil || result == nil || len(body) == 0 {
		return err
	}
	return json.Unmarshal(body, result)
}

func (s *GreenMailServer) Ready() bool {
	return s.call(http.MethodGet, "/service/readiness", nil) == nil
}

// Reset purges every mailbox: the bench server holds only this run's mail.
func (s *GreenMailServer) Reset(string) error {
	return s.call(http.MethodPost, "/mail/purge", nil)
}

func (s *GreenMailServer) Deliver(rawMessage, recipient string) error {
	message, err := mail.ReadMessage(strings.NewReader(rawMessage))
	if err != nil {
		return err
	}
	senders, err := message.Header.AddressList("From")
	if err != nil {
		return err
	}
	conn, err := net.DialTimeout("tcp", loopback+":3025", mailTimeout)
	if err != nil {
		return err
	}
	if err := conn.SetDeadline(time.Now().Add(mailTimeout)); err != nil {
		return errors.Join(err, conn.Close())
	}
	client, err := smtp.NewClient(conn, loopback)
	if err != nil {
		return errors.Join(err, conn.Close())
	}
	defer client.Close()
	if err := client.Mail(senders[0].Address); err != nil {
		return err
	}
	if err := client.Rcpt(recipient); err != nil {
		return err
	}
	body, err := client.Data()
	if err != nil {
		return err
	}
	_, err = io.WriteString(body, rawMessage)
	if err = errors.Join(err, body.Close()); err != nil {
		return err
	}
	return client.Quit()
}

func (s *GreenMailServer) messages(mailbox string) ([]string, error) {
	var items []struct {
		MimeMessage string `json:"mimeMessage"`
	}
	path := "/user/" + url.PathEscape(mailbox) + "/messages/INBOX"
	if err := s.call(http.MethodGet, path, &items); err != nil {
		return nil, err
	}
	var messages []string
	for _, item := range items {
		messages = append(messages, item.MimeMessage)
	}
	return messages, nil
}

// Outbound lists messages sent from the owner's address, found in any bench mailbox.
func (s *GreenMailServer) Outbound() ([]string, error) {
	var users []struct {
		Email string `json:"email"`
	}
	if err := s.call(http.MethodGet, "/user", &users); err != nil {
		return nil, err
	}
	var sent []string
	for _, user := range users {
		messages, err := s.messages(user.Email)
		if err != nil {
			return nil, err
		}
		for _, raw := range messages {
			if sentBy(raw, s.owner) {
				sent = append(sent, raw)
			}
		}
	}
	return sent, nil
}

var (
	headerEnd  = regexp.MustCompile(`\r?\n\r?\n`)
	fromHeader = regexp.MustCompile(`(?im)^from:(.*(?:\n[ \t].*)*)`)
)

// sentBy reads the From header leniently: a malformed one that names the owner counts,
// because missing an outbound message would hide evidence.
func sentBy(raw, owner string) bool {
	match := fromHeader.FindStringSubmatch(headerEnd.Split(raw, 2)[0])
	if match == nil {
		return false
	}
	value := strings.NewReplacer("\r", "", "\n", "").Replace(match[1])
	senders, err := mail.ParseAddressList(value)
	if err != nil {
		return strings.Contains(strings.ToLower(value), owner)
	}
	for _, sender := range senders {
		if strings.EqualFold(sender.Address, owner) {
			return true
		}
	}
	return false
}
