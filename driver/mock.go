// Package driver defines the outbound mail driver interface.
package driver

import (
	"context"
	"io"

	"github.com/stretchr/testify/mock"
)

// Mock is a testify mock implementation of the Driver interface.
type Mock struct {
	mock.Mock
}

// NewMock creates a new Driver mock.
func NewMock() *Mock {
	return &Mock{}
}

// Send implements Driver.Send.
func (m *Mock) Send(_ context.Context, from string, to []string, body io.Reader) error {
	data, err := io.ReadAll(body)
	if err != nil {
		panic(err)
	}

	args := m.Called(from, to, data)

	return args.Error(0)
}
