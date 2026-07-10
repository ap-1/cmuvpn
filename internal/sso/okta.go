package sso

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"

	"codeberg.org/wolverines/umvpn/internal/webauthn"
)

type oktaClient struct {
	http *http.Client
	base string
	rpID string
	log  *slog.Logger
}

func (c *oktaClient) authenticate(ctx context.Context, stateToken string, cr Credentials) (string, error) {
	r, err := c.introspect(ctx, stateToken)
	if err != nil {
		return "", fmt.Errorf("introspect: %w", err)
	}

	c.log.Info("introspect ok", "remediations", remediationNames(r))

	if r.remediation("identify") == nil {
		return "", fmt.Errorf("introspect: no 'identify' step (remediations: %s)", remediationNames(r))
	}

	r, err = c.idxPost(ctx, "/idp/idx/identify",
		map[string]any{"identifier": cr.Username, "stateHandle": r.StateHandle},
		"application/json")
	if err != nil {
		return "", fmt.Errorf("identify: %w", err)
	}

	c.log.Info("identify ok", "remediations", remediationNames(r))

	if r.remediation("challenge-authenticator") == nil {
		return "", fmt.Errorf("after identify: expected password challenge, got %s (%s)",
			remediationNames(r), r.messageText())
	}

	r, err = c.idxPost(ctx, "/idp/idx/challenge/answer",
		map[string]any{
			"credentials": map[string]any{"passcode": cr.Password},
			"stateHandle": r.StateHandle,
		},
		"application/json")
	if err != nil {
		return "", fmt.Errorf("password answer: %w", err)
	}

	c.log.Info("password accepted", "remediations", remediationNames(r))

	sel := r.remediation("select-authenticator-authenticate")
	if sel == nil {
		return "", fmt.Errorf("after password: no authenticator selection (%s); %s",
			remediationNames(r), r.messageText())
	}

	authID, err := selectWebauthn(sel)
	if err != nil {
		return "", err
	}

	c.log.Info("selecting webauthn authenticator", "id", authID)

	r, err = c.idxPost(ctx, "/idp/idx/challenge",
		map[string]any{
			"authenticator": map[string]any{"id": authID},
			"stateHandle":   r.StateHandle,
		},
		"application/json")
	if err != nil {
		return "", fmt.Errorf("select webauthn: %w", err)
	}

	challenge := r.CurrentAuthenticator.Value.ContextualData.ChallengeData.Challenge
	if challenge == "" {
		return "", fmt.Errorf("webauthn challenge missing from response (%s)", remediationNames(r))
	}

	c.log.Info("signing webauthn assertion")

	a, err := webauthn.Sign(c.rpID, challenge, cr.PrivKeyPEM)
	if err != nil {
		return "", fmt.Errorf("sign assertion: %w", err)
	}

	r, err = c.idxPost(ctx, "/idp/idx/challenge/answer",
		map[string]any{
			"credentials": map[string]any{
				"clientData":        base64.StdEncoding.EncodeToString(a.ClientDataJSON),
				"authenticatorData": base64.StdEncoding.EncodeToString(a.AuthenticatorData),
				"signatureData":     base64.StdEncoding.EncodeToString(a.Signature),
			},
			"stateHandle": r.StateHandle,
		},
		"application/json")
	if err != nil {
		return "", fmt.Errorf("webauthn answer: %w", err)
	}

	if r.Success == nil || r.Success.Href == "" {
		return "", fmt.Errorf("webauthn answer: no success-redirect (remediations: %s; %s)",
			remediationNames(r), r.messageText())
	}

	c.log.Info("passkey accepted", "success", r.Success.Name)

	return r.Success.Href, nil
}

func (c *oktaClient) introspect(ctx context.Context, stateToken string) (*idxResp, error) {
	return c.idxPost(ctx, "/idp/idx/introspect",
		map[string]any{"stateToken": stateToken},
		"application/ion+json; okta-version=1.0.0")
}

func (c *oktaClient) idxPost(ctx context.Context, path string, body any, contentType string) (*idxResp, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal idx body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+path, bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("build idx request: %w", err)
	}

	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json; okta-version=1.0.0")
	req.Header.Set("X-Okta-User-Agent-Extended", "okta-auth-js/7.14.0")

	if c.log.Enabled(ctx, slog.LevelDebug) {
		var jarCookies []string

		if c.http.Jar != nil {
			for _, ck := range c.http.Jar.Cookies(req.URL) {
				jarCookies = append(jarCookies, ck.Name)
			}
		}

		c.log.Debug("request", "path", path, "cookies", jarCookies, "body", raw)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("idx request: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read idx response: %w", err)
	}

	c.log.Debug("response", "path", path, "status", resp.StatusCode, "body", truncate(respBody, 300))

	var ir idxResp
	if err := json.Unmarshal(respBody, &ir); err != nil {
		return nil, fmt.Errorf("%s: parse reply (status %d): %w\nbody: %s",
			path, resp.StatusCode, err, truncate(respBody, 400))
	}

	if resp.StatusCode != http.StatusOK {
		return &ir, fmt.Errorf("%s: status %d: %s", path, resp.StatusCode, ir.messageText())
	}

	return &ir, nil
}

func selectWebauthn(sel *idxRemediation) (string, error) {
	for _, f := range sel.Value {
		if f.Name != "authenticator" {
			continue
		}

		for _, opt := range f.Options {
			form := map[string]string{}

			for _, fv := range opt.Value.Form.Value {
				var s string
				if json.Unmarshal(fv.Value, &s) == nil {
					form[fv.Name] = s
				}
			}

			if form["methodType"] == "webauthn" ||
				strings.Contains(strings.ToLower(opt.Label), "security key") {
				if id := form["id"]; id != "" {
					return id, nil
				}
			}
		}
	}

	return "", fmt.Errorf("no webauthn/security-key authenticator offered")
}

var (
	stateTokenRe = regexp.MustCompile(`stateToken"?\s*[:=]\s*"((?:\\.|[^"\\])*)"`)
	hexEscRe     = regexp.MustCompile(`\\x([0-9A-Fa-f]{2})`)
	uniEscRe     = regexp.MustCompile(`\\u([0-9A-Fa-f]{4})`)
)

func scrapeStateToken(page []byte) (string, error) {
	m := stateTokenRe.FindSubmatch(page)
	if m == nil {
		return "", fmt.Errorf("stateToken not found in sign-in page")
	}

	return jsUnescape(string(m[1])), nil
}

func jsUnescape(s string) string {
	s = hexEscRe.ReplaceAllStringFunc(s, func(m string) string {
		var b byte
		if _, err := fmt.Sscanf(m[2:], "%02x", &b); err != nil {
			return m
		}

		return string(rune(b))
	})
	s = uniEscRe.ReplaceAllStringFunc(s, func(m string) string {
		var r rune
		if _, err := fmt.Sscanf(m[2:], "%04x", &r); err != nil {
			return m
		}

		return string(r)
	})

	return strings.NewReplacer(`\/`, "/", `\"`, `"`, `\\`, `\`).Replace(s)
}
