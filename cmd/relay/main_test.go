package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"testing"
	"time"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"

	"github.com/teran/relay/driver"
	smtpWrapper "github.com/teran/relay/smtp"
)

func TestValidateValid(t *testing.T) {
	testCases := []struct {
		name string
		cfg  config
	}{
		{name: "printer", cfg: config{Driver: "printer", LogFormat: "text", Domain: "example.org"}},
		{name: "mailgun", cfg: config{
			Driver: "mailgun", LogFormat: "json", Domain: "example.org", MailgunAPIKey: "key",
			MailgunURL: "https://api.mailgun.net",
		}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)
			r.NoError(tc.cfg.Validate())
		})
	}
}

func TestValidateInvalid(t *testing.T) {
	testCases := []struct {
		name string
		cfg  config
	}{
		{name: "empty driver", cfg: config{LogFormat: "text", Domain: "example.org"}},
		{name: "unknown driver", cfg: config{Driver: "bogus", LogFormat: "text", Domain: "example.org"}},
		{name: "invalid log format", cfg: config{Driver: "printer", LogFormat: "xml", Domain: "example.org"}},
		{name: "empty domain", cfg: config{Driver: "printer", LogFormat: "text"}},
		{name: "invalid domain", cfg: config{Driver: "printer", LogFormat: "text", Domain: "not a domain"}},
		{name: "mailgun without api key", cfg: config{
			Driver: "mailgun", LogFormat: "text", Domain: "example.org",
			MailgunURL: "https://api.mailgun.net",
		}},
		{name: "mailgun without url", cfg: config{Driver: "mailgun", LogFormat: "text", Domain: "example.org", MailgunAPIKey: "key"}},
		{name: "mailgun with invalid url", cfg: config{
			Driver: "mailgun", LogFormat: "text", Domain: "example.org",
			MailgunAPIKey: "key", MailgunURL: "::not-a-url::",
		}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)
			r.Error(tc.cfg.Validate())
		})
	}
}

func TestNewDriver(t *testing.T) {
	testCases := []struct {
		name    string
		cfg     config
		wantErr bool
	}{
		{
			name: "mailgun",
			cfg: config{
				Driver:        "mailgun",
				Domain:        "example.org",
				MailgunAPIKey: "key",
				MailgunURL:    "https://api.mailgun.net",
			},
			wantErr: false,
		},
		{
			name: "printer",
			cfg: config{
				Driver: "printer",
				Domain: "example.org",
			},
			wantErr: false,
		},
		{
			name: "unknown",
			cfg: config{
				Driver: "bogus",
			},
			wantErr: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			r := require.New(t)

			d, err := newDriver(tc.cfg)
			if tc.wantErr {
				r.Error(err)
				r.Nil(d)
			} else {
				r.NoError(err)
				r.NotNil(d)
			}
		})
	}
}

func TestNewServer(t *testing.T) {
	r := require.New(t)

	be := smtpWrapper.NewBackend(driver.NewMock())

	s, err := newServer(config{
		Addr:              ":2525",
		Domain:            "example.org",
		MaxMessageBytes:   1024,
		MaxRecipients:     7,
		AllowInsecureAuth: true,
	}, be)
	r.NoError(err)
	r.NotNil(s)
	r.Equal(":2525", s.Addr)
	r.Equal("example.org", s.Domain)
	r.Equal(int64(1024), s.MaxMessageBytes)
	r.Equal(7, s.MaxRecipients)
	r.True(s.AllowInsecureAuth)
	r.Equal(serverTimeout, s.WriteTimeout)
	r.Equal(serverTimeout, s.ReadTimeout)
}

func TestNewMetricsServer(t *testing.T) {
	r := require.New(t)

	s := newMetricsServer(":8081")
	r.NotNil(s)
	r.Equal(":8081", s.Addr)
	r.NotNil(s.Handler)
	r.Equal(serverTimeout, s.ReadHeaderTimeout)
}

func TestNewTLSServer(t *testing.T) {
	r := require.New(t)

	certPEM, keyPEM := generateTestCert(t)

	s, err := newTLSServer(config{
		Addr:           ":2525",
		Domain:         "example.org",
		TLSAddr:        ":465",
		TLSCertificate: string(certPEM),
		TLSKey:         string(keyPEM),
	}, smtpWrapper.NewBackend(driver.NewMock()))
	r.NoError(err)
	r.NotNil(s)
	r.Equal(":465", s.Addr)
	r.NotNil(s.TLSConfig)
	r.Len(s.TLSConfig.Certificates, 1)
}

func TestNewTLSServerBadCert(t *testing.T) {
	r := require.New(t)

	s, err := newTLSServer(config{
		TLSCertificate: "not a pem cert",
		TLSKey:         "not a pem key",
	}, smtpWrapper.NewBackend(driver.NewMock()))
	r.Error(err)
	r.Nil(s)
}

func TestSetupLogging(t *testing.T) {
	require.NotPanics(t, func() {
		setupLogging(config{LogFormat: "text", LogLevel: log.PanicLevel})
	})
	require.NotPanics(t, func() {
		setupLogging(config{LogFormat: "json", LogLevel: log.PanicLevel})
	})
}

func TestLoadConfig(t *testing.T) {
	t.Setenv("RELAY_DRIVER", "printer")
	t.Setenv("RELAY_DOMAIN", "example.org")

	cfg := loadConfig()
	require.Equal(t, "printer", cfg.Driver)
	require.Equal(t, "example.org", cfg.Domain)
}

func TestLoadConfigPanicsOnInvalid(t *testing.T) {
	t.Setenv("RELAY_DRIVER", "printer")
	t.Setenv("RELAY_DOMAIN", "not a domain")

	require.Panics(t, func() { loadConfig() })
}

func TestMainPanicsOnInvalidConfig(t *testing.T) {
	t.Setenv("RELAY_DRIVER", "bogus")
	t.Setenv("RELAY_DOMAIN", "example.org")

	require.Panics(t, func() { main() })
}

func TestRunPanicsOnInvalidDriver(t *testing.T) {
	require.Panics(t, func() {
		run(config{Driver: "bogus", Domain: "example.org"})
	})
}

func TestRunPanicsOnServerError(t *testing.T) {
	ln1 := testListener(t)
	ln2 := testListener(t)

	cfg := config{
		Driver:      "printer",
		Domain:      "example.org",
		LogFormat:   "text",
		LogLevel:    log.PanicLevel,
		Addr:        ln1.Addr().String(),
		MetricsAddr: ln2.Addr().String(),
	}

	require.Panics(t, func() { run(cfg) })
}

func TestRunPanicsOnTLSServerError(t *testing.T) {
	ln1 := testListener(t)
	ln2 := testListener(t)

	certPEM, keyPEM := generateTestCert(t)

	cfg := config{
		Driver:         "printer",
		Domain:         "example.org",
		LogFormat:      "text",
		LogLevel:       log.PanicLevel,
		Addr:           ln1.Addr().String(),
		MetricsAddr:    ln1.Addr().String(),
		EnableTLS:      true,
		TLSAddr:        ln2.Addr().String(),
		TLSCertificate: string(certPEM),
		TLSKey:         string(keyPEM),
	}

	require.Panics(t, func() { run(cfg) })
}

func testListener(t *testing.T) net.Listener {
	t.Helper()

	var lc net.ListenConfig
	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	t.Cleanup(func() { _ = ln.Close() })

	return ln
}

func generateTestCert(t *testing.T) ([]byte, []byte) {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "localhost"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		DNSNames:     []string{"localhost"},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	require.NoError(t, err)

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	return certPEM, keyPEM
}
