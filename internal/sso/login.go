package sso

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/ap-1/duopasskey"
	"github.com/ap-1/shibboleth"
)

type Credentials struct {
	Username   string
	Password   string
	PrivKeyPEM []byte
}

type Params struct {
	Client     *http.Client
	Log        *slog.Logger
	SSOURL     string
	Backend    string
	CookieName string
	Creds      Credentials
}

func SignIn(ctx context.Context, p Params, done func(*http.Response) bool) error {
	return shibboleth.Login(ctx, p.Client, p.SSOURL, shibboleth.Options{
		Username: p.Creds.Username,
		Password: p.Creds.Password,
		MFA: func(ctx context.Context, client *http.Client, prompt *url.URL) (string, error) {
			p.Log.Info("reached Duo prompt", "stage", "duo", "host", prompt.Host)

			next, err := duopasskey.Authenticate(ctx, client, prompt, p.Creds.PrivKeyPEM)
			if err != nil {
				return "", fmt.Errorf("duo: %w", err)
			}

			p.Log.Info("passkey accepted", "stage", "duo")

			return next, nil
		},
		Done: done,
	})
}

func Login(ctx context.Context, p Params) (string, error) {
	err := SignIn(ctx, p, func(*http.Response) bool {
		return cookieValue(p.Client.Jar, p.Backend, p.CookieName) != ""
	})
	if err != nil {
		return "", err
	}

	token := cookieValue(p.Client.Jar, p.Backend, p.CookieName)
	if token == "" {
		return "", fmt.Errorf("%s cookie was empty", p.CookieName)
	}

	return token, nil
}

func Probe(ctx context.Context, p Params) error {
	if err := shibboleth.Probe(ctx, p.Client, p.SSOURL); err != nil {
		return err
	}

	p.Log.Info("shibboleth password form reached")

	return nil
}

func cookieValue(jar http.CookieJar, host, name string) string {
	if jar == nil {
		return ""
	}

	u := &url.URL{Scheme: "https", Host: host, Path: "/"}
	for _, c := range jar.Cookies(u) {
		if c.Name == name {
			return c.Value
		}
	}

	return ""
}
