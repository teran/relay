package mailgun

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	mg "github.com/mailgun/mailgun-go/v4"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestMailgunDriver(t *testing.T) {
	r := require.New(t)

	mgMsg := newMgMessage("from@example.com", "test message", "test message")

	mgImpl := &mailgunImplMock{}
	mgImpl.On(
		"NewMIMEMessage", []byte("test message"), []string(nil),
	).Return(mgMsg).Once()
	mgImpl.On("Send", mgMsg).Return("<resp>", "<id>", nil).Once()

	d := New(mgImpl)
	err := d.Send(
		context.Background(),
		"from@example.org", []string{"to@example.org"}, strings.NewReader("test message"),
	)
	r.NoError(err)
}

func TestMailgunDriverSendError(t *testing.T) {
	r := require.New(t)

	mgMsg := newMgMessage("from@example.com", "test message", "test message")

	mgImpl := &mailgunImplMock{}
	mgImpl.On(
		"NewMIMEMessage", []byte("test message"), []string(nil),
	).Return(mgMsg).Once()
	mgImpl.On("Send", mgMsg).Return("<resp>", "<id>", errors.New("send failed")).Once()

	d := New(mgImpl)
	err := d.Send(
		context.Background(),
		"from@example.org", []string{"to@example.org"}, strings.NewReader("test message"),
	)
	r.Error(err)
	r.Contains(err.Error(), "send failed")
}

func TestMailgunDriverAddRecipientError(t *testing.T) {
	r := require.New(t)

	// A message already at the recipient limit makes the next AddRecipient
	// call fail.
	mgMsg := newMgMessage(
		"from@example.com", "test message", "test message",
		manyRecipients(mg.MaxNumberOfRecipients)...,
	)

	mgImpl := &mailgunImplMock{}
	mgImpl.On(
		"NewMIMEMessage", []byte("test message"), []string(nil),
	).Return(mgMsg).Once()

	d := New(mgImpl)
	err := d.Send(
		context.Background(),
		"from@example.org", []string{"to@example.org"}, strings.NewReader("test message"),
	)
	r.Error(err)
	r.Contains(err.Error(), "error adding recipient")
}

func manyRecipients(n int) []string {
	recs := make([]string, 0, n)
	for i := range n {
		recs = append(recs, fmt.Sprintf("user%d@example.org", i))
	}

	return recs
}

type mailgunImplMock struct {
	mock.Mock
}

func (m *mailgunImplMock) NewMIMEMessage(body io.ReadCloser, to ...string) *mg.Message {
	data, err := io.ReadAll(body)
	if err != nil {
		panic(err)
	}

	args := m.Called(data, to)
	msg, ok := args.Get(0).(*mg.Message)
	if !ok {
		panic("expected *mg.Message")
	}

	return msg
}

func (m *mailgunImplMock) Send(_ context.Context, msg *mg.Message) (string, string, error) {
	args := m.Called(msg)

	return args.String(0), args.String(1), args.Error(2)
}

func newMgMessage(from, subject, text string, to ...string) *mg.Message {
	return mg.NewMessage(from, subject, text, to...)
}
