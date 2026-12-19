package printer

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	r := require.New(t)
	r.IsType(&printer{}, New())
}

func TestSend(t *testing.T) {
	r := require.New(t)

	err := New().Send(context.Background(), "from@example.org", []string{"to@example.org"}, strings.NewReader("hello"))
	r.NoError(err)
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) {
	return 0, errors.New("read error")
}

func TestSendReadError(t *testing.T) {
	r := require.New(t)

	err := New().Send(context.Background(), "from", []string{"to"}, errReader{})
	r.Error(err)
	r.EqualError(err, "read error")
}
