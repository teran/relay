// Package smtp implements the go-smtp backend and session that buffer a
// message and forward it to the outbound driver.
package smtp

import (
	smtp "github.com/emersion/go-smtp"

	"github.com/teran/relay/driver"
)

// Backend is the go-smtp backend interface.
type Backend = smtp.Backend

// compile-time assertion that the concrete backend satisfies the go-smtp
// Backend interface.
var _ Backend = (*backend)(nil)

type backend struct {
	d driver.Driver
}

// NewBackend creates an SMTP backend that forwards messages to the driver.
func NewBackend(d driver.Driver) *backend {
	return &backend{
		d: d,
	}
}

// NewSession returns a new session that buffers a message and forwards it to
// the driver. It must return smtp.Session to satisfy the go-smtp Backend
// interface (the signature is fixed by the upstream interface).
func (b *backend) NewSession(_ *smtp.Conn) (smtp.Session, error) {
	return newSession(b.d), nil
}
