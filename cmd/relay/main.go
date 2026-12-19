// Command relay is an SMTP relay that forwards messages to an HTTP driver.
package main

import (
	"crypto/tls"
	"net/http"
	"time"

	smtp "github.com/emersion/go-smtp"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/kelseyhightower/envconfig"
	mg "github.com/mailgun/mailgun-go/v4"
	"github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	log "github.com/sirupsen/logrus"
	"golang.org/x/sync/errgroup"

	"github.com/teran/relay/driver"
	"github.com/teran/relay/driver/mailgun"
	"github.com/teran/relay/driver/printer"
	smtpWrapper "github.com/teran/relay/smtp"
)

var (
	appVersion     = "n/a (dev build)"
	buildTimestamp = "undefined"
)

// serverTimeout is the read/write timeout applied to the SMTP and metrics
// servers.
const serverTimeout = 10 * time.Second

type config struct {
	LogLevel          log.Level `envconfig:"LOG_LEVEL" default:"INFO"`
	LogFormat         string    `envconfig:"LOG_FORMAT" default:"text"`
	Addr              string    `envconfig:"ADDR" default:":25"`
	EnableTLS         bool      `envconfig:"ENABLE_TLS" default:"false"`
	TLSAddr           string    `envconfig:"TLS_ADDR" default:":465"`
	TLSCertificate    string    `envconfig:"TLS_CERTIFICATE"`
	TLSKey            string    `envconfig:"TLS_KEY"`
	Driver            string    `envconfig:"DRIVER" required:"true"`
	AllowInsecureAuth bool      `envconfig:"ALLOW_INSECURE_AUTH"`
	AuthDisabled      bool      `envconfig:"AUTH_DISABLED"`
	Domain            string    `envconfig:"DOMAIN" required:"true"`
	MailgunAPIKey     string    `envconfig:"MAILGUN_API_KEY"`
	MailgunURL        string    `envconfig:"MAILGUN_URL"`
	MaxMessageBytes   int64     `envconfig:"MAX_MESSAGE_BYTES" default:"1048576"`
	MaxRecipients     int       `envconfig:"MAX_RECIPIENTS" default:"5"`
	MetricsAddr       string    `envconfig:"METRICS_ADDR" default:":8081" `
}

func (c config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Driver, validation.Required, validation.In("mailgun", "printer")),
		validation.Field(&c.LogFormat, validation.In("text", "json")),
		validation.Field(&c.Domain, validation.Required, is.Domain),
		validation.Field(&c.MailgunAPIKey, validation.When(c.Driver == "mailgun", validation.Required)),
		validation.Field(&c.MailgunURL, validation.When(c.Driver == "mailgun", validation.Required, is.URL)),
	)
}

func main() {
	cfg := loadConfig()
	setupLogging(cfg)
	run(cfg)
}

// loadConfig reads and validates the configuration from the environment,
// panicking if the environment is incomplete or invalid.
func loadConfig() config {
	var cfg config
	envconfig.MustProcess("RELAY", &cfg)

	if err := cfg.Validate(); err != nil {
		panic(err)
	}

	return cfg
}

// setupLogging applies the configured log level and format and logs the
// startup banner.
func setupLogging(cfg config) {
	log.SetLevel(cfg.LogLevel)

	switch cfg.LogFormat {
	case "json":
		log.SetFormatter(&log.JSONFormatter{})
	default:
		lf := new(log.TextFormatter)
		lf.FullTimestamp = true
		log.SetFormatter(lf)
	}

	log.WithFields(log.Fields{
		"app_version":     appVersion,
		"build_timestamp": buildTimestamp,
	}).Infof("initializing application")
}

// run wires the driver, backend and servers and serves until a listener or
// the metrics server fails.
func run(cfg config) {
	dr, err := newDriver(cfg)
	if err != nil {
		panic(err)
	}

	be := smtpWrapper.NewBackend(dr)

	var g errgroup.Group
	startServer(&g, cfg, be)

	if cfg.EnableTLS {
		startTLSServer(&g, cfg, be)
	}

	startMetricsServer(&g, cfg.MetricsAddr)

	if err := g.Wait(); err != nil {
		panic(err)
	}
}

// newDriver returns the configured outbound driver. It must return the
// driver.Driver interface because it selects between the mailgun and printer
// adapters, which are distinct concrete types.
func newDriver(cfg config) (driver.Driver, error) {
	log.Tracef("mailing driver `%s` requested ...", cfg.Driver)

	switch cfg.Driver {
	case "mailgun":
		mgCli := mg.NewMailgun(cfg.Domain, cfg.MailgunAPIKey)
		mgCli.SetAPIBase(cfg.MailgunURL)

		return mailgun.New(mgCli), nil
	case "printer":
		return printer.New(), nil
	default:
		return nil, errors.Errorf("unexpected driver: `%s`", cfg.Driver)
	}
}

func startServer(g *errgroup.Group, cfg config, be smtp.Backend) {
	s, err := newServer(cfg, be)
	if err != nil {
		panic(err)
	}

	log.WithFields(log.Fields{
		"addr":   cfg.Addr,
		"domain": cfg.Domain,
	}).Trace("initializing SMTP server ...")

	g.Go(func() error {
		return s.ListenAndServe()
	})
}

func startTLSServer(g *errgroup.Group, cfg config, be smtp.Backend) {
	ts, err := newTLSServer(cfg, be)
	if err != nil {
		panic(err)
	}

	log.WithFields(log.Fields{
		"addr":   cfg.TLSAddr,
		"domain": cfg.Domain,
	}).Trace("initializing SMTPS server ...")

	g.Go(func() error {
		return ts.ListenAndServeTLS()
	})
}

func startMetricsServer(g *errgroup.Group, addr string) {
	g.Go(func() error {
		return newMetricsServer(addr).ListenAndServe()
	})
}

func newServer(cfg config, be smtp.Backend) (*smtp.Server, error) {
	s := smtp.NewServer(be)

	s.Addr = cfg.Addr
	s.Domain = cfg.Domain
	s.MaxMessageBytes = cfg.MaxMessageBytes
	s.MaxRecipients = cfg.MaxRecipients
	s.AllowInsecureAuth = cfg.AllowInsecureAuth
	s.WriteTimeout = serverTimeout
	s.ReadTimeout = serverTimeout

	return s, nil
}

func newMetricsServer(addr string) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           promhttp.Handler(),
		ReadHeaderTimeout: serverTimeout,
	}
}

func newTLSServer(cfg config, be smtp.Backend) (*smtp.Server, error) {
	keypair, err := tls.X509KeyPair([]byte(cfg.TLSCertificate), []byte(cfg.TLSKey))
	if err != nil {
		return nil, err
	}

	s, err := newServer(cfg, be)
	if err != nil {
		return nil, err
	}

	s.Addr = cfg.TLSAddr
	s.TLSConfig = &tls.Config{Certificates: []tls.Certificate{keypair}}

	return s, nil
}
