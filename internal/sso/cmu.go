package sso

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

var passwordFormRe = regexp.MustCompile(`name="j_username"`)

func submitPassword(ctx context.Context, client *http.Client, log *slog.Logger, page []byte, resp *http.Response, cr Credentials) (*url.URL, error) {
	form := parseForm(string(page))
	if form == nil || form.action == "" {
		return nil, fmt.Errorf("could not find Shibboleth password form")
	}

	action, err := resp.Request.URL.Parse(form.action)
	if err != nil {
		return nil, fmt.Errorf("bad password form action %q: %w", form.action, err)
	}

	vals := url.Values{}
	for k, v := range form.fields {
		vals.Set(k, v)
	}

	vals.Set("j_username", cr.Username)
	vals.Set("j_password", cr.Password)

	if vals.Get("_eventId_proceed") == "" {
		vals.Set("_eventId_proceed", "Login")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, action.String(), strings.NewReader(vals.Encode()))
	if err != nil {
		return nil, fmt.Errorf("build password request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	r2, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("submit password: %w", err)
	}

	_, _ = io.Copy(io.Discard, r2.Body)
	_ = r2.Body.Close()

	final := r2.Request.URL
	if !strings.HasSuffix(final.Host, ".duosecurity.com") {
		return nil, fmt.Errorf("did not reach Duo after password (landed on %s); check username/password", final.Host)
	}

	log.Info("reached Duo prompt", "stage", "duo", "host", final.Host)

	return final, nil
}
