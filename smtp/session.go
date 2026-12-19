package smtp

import (
	"bytes"
	"context"
	"io"

	smtp "github.com/emersion/go-smtp"
	log "github.com/sirupsen/logrus"

	"github.com/teran/relay/driver"
)

var _ smtp.Session = (*session)(nil)

type session struct {
	from string
	to   []string
	body []byte

	d driver.Driver
}

func newSession(d driver.Driver) *session {
	return &session{
		d: d,
	}
}

func (s *session) Reset() {
}

func (s *session) Logout() error {
	log.WithFields(log.Fields{
		"from": s.from,
		"to":   s.to,
		"body": string(s.body),
	}).Debugf("on logout")

	return nil
}

func (s *session) Mail(from string, _ *smtp.MailOptions) error {
	s.from = from

	return nil
}

func (s *session) Rcpt(to string, _ *smtp.RcptOptions) error {
	s.to = append(s.to, to)

	return nil
}

func (s *session) Data(r io.Reader) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	s.body = data

	if s.from != "" && len(s.to) > 0 && len(s.body) > 0 {
		log.Infof("Sending message to: %#v", s.to)

		return s.d.Send(context.Background(), s.from, s.to, bytes.NewReader(s.body))
	}

	log.Info("No data provided: nothing to send")

	return nil
}
