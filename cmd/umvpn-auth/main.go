package main

import (
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"os"
	"strings"

	"codeberg.org/ScottyLabs/umvpn/internal/anyconnect"
	"codeberg.org/ScottyLabs/umvpn/internal/record"
	"codeberg.org/ScottyLabs/umvpn/internal/sso"
)

func main() {
	server := flag.String("server", "vpn.cmu.edu", "VPN concentrator hostname")
	group := flag.String("group", "Full VPN", "tunnel group name")
	verbose := flag.Bool("verbose", false, "enable verbose logging")
	probe := flag.Bool("probe", false, "credential-free diagnostic: run the pre-credential stages, then exit")

	flag.Parse()

	ctx := context.Background()
	logger := newLogger(*verbose)

	tr := &http.Transport{TLSClientConfig: &tls.Config{}}
	jar, _ := cookiejar.New(nil)

	plain, ssoClient := &http.Client{Transport: tr}, &http.Client{Transport: uaTransport{tr}, Jar: jar}

	var creds sso.Credentials

	if !*probe {
		var err error
		if creds, err = readCreds(os.Stdin); err != nil {
			log.Fatalf("credentials: %v", err)
		}
	}

	backend, err := anyconnect.Resolve(ctx, plain, *server)
	if err != nil {
		logger.Warn("could not resolve backend", "err", err)

		backend = *server
	}

	if backend != *server {
		logger.Info("resolved backend", "from", *server, "to", backend)
	}

	c := anyconnect.Concentrator{URL: "https://" + backend + "/", Group: *group, HTTP: plain, Log: logger}

	logger.Info("init", "server", backend, "group", *group)

	ch, err := c.Init(ctx)
	if err != nil {
		log.Fatalf("init: %v", err)
	}

	params := sso.Params{
		Client:     ssoClient,
		Log:        logger,
		SSOURL:     ch.URL,
		Backend:    backend,
		CookieName: ch.CookieName,
	}

	if *probe {
		if err := sso.Probe(ctx, params); err != nil {
			log.Fatalf("probe: %v", err)
		}

		logger.Info("init: all pre-credential stages work")

		return
	}

	logger.Info("sso")

	params.Creds = creds

	token, err := sso.Login(ctx, params)
	if err != nil {
		log.Fatalf("sso: %v", err)
	}

	logger.Info("auth-reply")

	sess, err := c.AuthReply(ctx, ch, token)
	if err != nil {
		log.Fatalf("auth-reply: %v", err)
	}

	if sess.Banner != "" {
		logger.Info("banner", "text", sess.Banner)
	}

	if _, err := os.Stdout.Write(record.Encode(sess.CertHash, c.URL, sess.Token)); err != nil {
		log.Fatalf("write handoff: %v", err)
	}

	logger.Info("handed off to umvpn")
}

func newLogger(verbose bool) *slog.Logger {
	level := slog.LevelInfo

	if verbose {
		level = slog.LevelDebug
	}

	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			switch a.Key {
			case "password", "passcode", "clientData", "authenticatorData", "signatureData":
				return slog.String(a.Key, "<redacted>")
			case slog.TimeKey:
				if len(groups) == 0 {
					return slog.Attr{}
				}
			}

			return a
		},
	}))
}

func readCreds(r io.Reader) (sso.Credentials, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return sso.Credentials{}, fmt.Errorf("read stdin: %w", err)
	}

	fields, err := record.Decode(raw, 3)
	if err != nil {
		return sso.Credentials{}, fmt.Errorf("%w (want USERNAME, PASSWORD, PRIVKEY_PEM)", err)
	}

	cr := sso.Credentials{Username: fields[0], Password: fields[1], PrivKeyPEM: []byte(fields[2])}

	switch {
	case cr.Username == "":
		return sso.Credentials{}, fmt.Errorf("empty username")
	case cr.Password == "":
		return sso.Credentials{}, fmt.Errorf("empty password")
	case !strings.HasPrefix(strings.TrimSpace(fields[2]), "-----BEGIN"):
		return sso.Credentials{}, fmt.Errorf("PRIVKEY_PEM does not look like PEM (must start with -----BEGIN)")
	}

	return cr, nil
}

const browserUA = "Mozilla/5.0 (X11; Linux x86_64; rv:128.0) Gecko/20100101 Firefox/128.0"

type uaTransport struct{ rt http.RoundTripper }

func (t uaTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", browserUA)
	}

	return t.rt.RoundTrip(req) //nolint:wrapcheck // transports return the underlying error unwrapped
}
