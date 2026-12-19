package driver

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewMock(t *testing.T) {
	r := require.New(t)

	m := NewMock()
	r.NotNil(m)
	r.IsType(&Mock{}, m)
}

func TestMockSend(t *testing.T) {
	r := require.New(t)

	m := NewMock()
	m.On("Send", "from@example.org", []string{"to@example.org"}, []byte("hello")).
		Return(nil).Once()

	err := m.Send(context.Background(), "from@example.org", []string{"to@example.org"}, bytes.NewBufferString("hello"))
	r.NoError(err)
	m.AssertExpectations(t)
}
