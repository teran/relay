// Package smtp implements the go-smtp backend and session that buffer a
// message and forward it to the outbound driver.
package smtp

import (
	smtp "github.com/emersion/go-smtp"

	"github.com/teran/relay/driver"
)

// compile-time assertion that the concrete backend satisfies the go-smtp
// Backend interface.
var _ smtp.Backend = (*Backend)(nil)

// Backend is a go-smtp backend that buffers messages and forwards them to the
// driver.
type Backend struct {
	d driver.Driver
}

// NewBackend creates an SMTP backend that forwards messages to the driver.
func NewBackend(d driver.Driver) *Backend {
	return &Backend{
		d: d,
	}
}

// NewSession returns a new session that buffers a message and forwards it to
// the driver. It must return smtp.Session to satisfy the go-smtp Backend
// interface (the signature is fixed by the upstream interface).
func (b *Backend) NewSession(_ *smtp.Conn) (smtp.Session, error) {
	return newSession(b.d), nil
}
