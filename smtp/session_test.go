package smtp

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/teran/relay/driver"
)

type sessionTestSuite struct {
	driver  *driver.Mock
	session *session
}

func newTestSession(t *testing.T) (*sessionTestSuite, func()) {
	t.Helper()

	m := driver.NewMock()
	s := newSession(m)

	return &sessionTestSuite{driver: m, session: s}, func() { m.AssertExpectations(t) }
}

func TestSessionSendMail(t *testing.T) {
	ts, assert := newTestSession(t)
	defer assert()

	r := require.New(t)

	r.NoError(ts.session.Mail("from-addr", nil))
	r.NoError(ts.session.Rcpt("some-addr1", nil))
	r.NoError(ts.session.Rcpt("some-addr2", nil))

	ts.driver.On(
		"Send", "from-addr", []string{"some-addr1", "some-addr2"}, []byte("hello"),
	).Return(nil).Once()

	r.NoError(ts.session.Data(strings.NewReader("hello")))
}

func TestSessionNoDataToSend(t *testing.T) {
	ts, assert := newTestSession(t)
	defer assert()

	r := require.New(t)

	// No from, no to, empty body -> nothing is sent.
	r.NoError(ts.session.Data(strings.NewReader("")))

	// From and to set but empty body -> nothing is sent.
	ts2, assert2 := newTestSession(t)
	defer assert2()

	r.NoError(ts2.session.Mail("from-addr", nil))
	r.NoError(ts2.session.Rcpt("to-addr", nil))
	r.NoError(ts2.session.Data(strings.NewReader("")))

	// From and body set but no recipients -> nothing is sent.
	ts3, assert3 := newTestSession(t)
	defer assert3()

	r.NoError(ts3.session.Mail("from-addr", nil))
	r.NoError(ts3.session.Data(strings.NewReader("hello")))
}

func TestSessionDataReadError(t *testing.T) {
	ts, assert := newTestSession(t)
	defer assert()

	r := require.New(t)

	r.NoError(ts.session.Mail("from-addr", nil))
	r.NoError(ts.session.Rcpt("to-addr", nil))

	err := ts.session.Data(&failReader{})
	r.Error(err)
	r.EqualError(err, "read error")
}

func TestSessionReset(t *testing.T) {
	ts, assert := newTestSession(t)
	defer assert()

	r := require.New(t)

	r.NoError(ts.session.Mail("from-addr", nil))
	r.NoError(ts.session.Rcpt("to-addr", nil))
	ts.session.Reset()

	// After Reset no state remains; no Send should be triggered.
	r.NoError(ts.session.Data(strings.NewReader("")))
}

func TestSessionLogout(t *testing.T) {
	ts, assert := newTestSession(t)
	defer assert()

	r := require.New(t)

	r.NoError(ts.session.Mail("from-addr", nil))
	r.NoError(ts.session.Logout())
}

type failReader struct{}

func (failReader) Read([]byte) (int, error) {
	return 0, errors.New("read error")
}
