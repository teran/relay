// Package driver defines the outbound mail driver interface.
package driver

import (
	"context"
	"io"
)

// Driver forwards an outbound mail message to an upstream.
type Driver interface {
	Send(ctx context.Context, from string, to []string, body io.Reader) error
}
