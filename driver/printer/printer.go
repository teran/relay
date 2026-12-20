// Package printer implements a debug driver that logs the message instead of
// sending it.
package printer

import (
	"context"
	"io"

	log "github.com/sirupsen/logrus"
	"github.com/teran/relay/driver"
)

var _ driver.Driver = (*printer)(nil)

type printer struct{}

// New creates a printer driver.
func New() driver.Driver {
	return &printer{}
}

func (u *printer) Send(_ context.Context, from string, to []string, r io.Reader) error {
	message, err := io.ReadAll(r)
	if err != nil {
		return err
	}

	log.WithFields(log.Fields{
		"driver":  "printer",
		"from":    from,
		"to":      to,
		"message": string(message),
	}).Infof("Fake sending email")

	return nil
}
