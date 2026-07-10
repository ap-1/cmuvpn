package sso

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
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
	RPID       string
	Creds      Credentials
}

func Login(ctx context.Context, p Params) (string, error) {
	page, resp, err := loadSignInPage(ctx, p.Client, p.Log, p.SSOURL) //nolint:bodyclose
	if err != nil {
		return "", fmt.Errorf("load sign-in page: %w", err)
	}

	base := resp.Request.URL.Scheme + "://" + resp.Request.URL.Host

	rpID := p.RPID
	if rpID == "" {
		rpID = resp.Request.URL.Host
	}

	stateToken, err := scrapeStateToken(page)
	if err != nil {
		return "", err
	}

	oc := &oktaClient{http: p.Client, base: base, rpID: rpID, log: p.Log.With("stage", "idx")}

	successHref, err := oc.authenticate(ctx, stateToken, p.Creds)
	if err != nil {
		return "", err
	}

	token, err := followSAML(ctx, p.Client, p.Log, successHref, p.Backend, p.CookieName)
	if err != nil {
		return "", err
	}

	if token == "" {
		return "", fmt.Errorf("%s cookie was empty", p.CookieName)
	}

	return token, nil
}

func Probe(ctx context.Context, p Params) error {
	page, resp, err := loadSignInPage(ctx, p.Client, p.Log, p.SSOURL) //nolint:bodyclose
	if err != nil {
		return err
	}

	base := resp.Request.URL.Scheme + "://" + resp.Request.URL.Host

	rpID := p.RPID
	if rpID == "" {
		rpID = resp.Request.URL.Host
	}

	p.Log.Info("sign-in page reached", "okta-base", base, "rpID", rpID, "url", resp.Request.URL.String())

	stateToken, err := scrapeStateToken(page)
	if err != nil {
		return fmt.Errorf("%w (sign-in page was %d bytes)", err, len(page))
	}

	p.Log.Info("scraped stateToken", "len", len(stateToken))

	oc := &oktaClient{http: p.Client, base: base, rpID: rpID, log: p.Log.With("stage", "idx")}

	r, err := oc.introspect(ctx, stateToken)
	if err != nil {
		return fmt.Errorf("introspect: %w", err)
	}

	p.Log.Info("introspect ok", "remediations", remediationNames(r))

	return nil
}

func loadSignInPage(ctx context.Context, client *http.Client, log *slog.Logger, ssoURL string) ([]byte, *http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ssoURL, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("build sso request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("open sso url: %w", err)
	}

	return relay(ctx, client, log.With("stage", "signin"), resp, func(page []byte, _ *http.Response) bool {
		return stateTokenRe.Match(page)
	})
}

func followSAML(ctx context.Context, client *http.Client, log *slog.Logger, startURL, host, cookieName string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, startURL, nil)
	if err != nil {
		return "", fmt.Errorf("build SAML request: %w", err)
	}

	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("start SAML follow: %w", err)
	}

	_, _, err = relay(ctx, client, log.With("stage", "saml"), resp, func(_ []byte, _ *http.Response) bool { //nolint:bodyclose
		return cookieValue(client.Jar, host, cookieName) != ""
	})
	if err != nil {
		return "", err
	}

	return cookieValue(client.Jar, host, cookieName), nil
}

func truncate(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n]) + "..."
	}

	return string(b)
}
