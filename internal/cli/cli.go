package cli

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/ap-1/cmuvpn/internal/record"
	"github.com/ap-1/cmuvpn/internal/sso"
)

func Logger(verbose bool) *slog.Logger {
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

func Credentials(r io.Reader) (sso.Credentials, error) {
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

type UATransport struct{ RT http.RoundTripper }

func (t UATransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", browserUA)
	}

	return t.RT.RoundTrip(req) //nolint:wrapcheck // transports return the underlying error unwrapped
}
