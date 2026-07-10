package anyconnect

import (
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
)

type Concentrator struct {
	URL   string
	Group string
	HTTP  *http.Client
	Log   *slog.Logger
}

type SSOChallenge struct {
	URL        string
	CookieName string
	opaque     *opaque
}

type Session struct {
	Token    string
	CertHash string
	Banner   string
}

func Resolve(ctx context.Context, client *http.Client, server string) (string, error) {
	noRedirect := *client
	noRedirect.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+server+"/", nil)
	if err != nil {
		return "", fmt.Errorf("build resolve request: %w", err)
	}

	resp, err := noRedirect.Do(req)
	if err != nil {
		return "", fmt.Errorf("resolve backend: %w", err)
	}

	_ = resp.Body.Close()

	if resp.StatusCode/100 == 3 {
		if loc := resp.Header.Get("Location"); loc != "" {
			if u, err := url.Parse(loc); err == nil && u.Host != "" {
				return u.Host, nil
			}
		}
	}

	return server, nil
}

func (c Concentrator) Init(ctx context.Context) (*SSOChallenge, error) {
	resp, err := c.postConfigAuth(ctx, &configAuth{
		Client:               "vpn",
		Type:                 "init",
		AggregateAuthVersion: 2,
		Version:              &version{Who: "vpn", Value: clientVersion},
		DeviceID:             deviceID,
		GroupSelect:          c.Group,
		GroupAccess:          c.URL,
		Capabilities:         &capabilities{AuthMethod: "single-sign-on-v2"},
	})
	if err != nil {
		return nil, err
	}

	if resp.Opaque == nil {
		return nil, fmt.Errorf("init response missing <opaque>")
	}

	if resp.Auth == nil || resp.Auth.SSOV2Login == "" {
		return nil, fmt.Errorf("init response missing <sso-v2-login>")
	}

	cookieName := resp.Auth.SSOV2TokenCookieName
	if cookieName == "" {
		cookieName = "acSamlv2Token"
	}

	return &SSOChallenge{URL: resp.Auth.SSOV2Login, CookieName: cookieName, opaque: resp.Opaque}, nil
}

func (c Concentrator) AuthReply(ctx context.Context, ch *SSOChallenge, ssoToken string) (*Session, error) {
	resp, err := c.postConfigAuth(ctx, &configAuth{
		Client:               "vpn",
		Type:                 "auth-reply",
		AggregateAuthVersion: 2,
		Version:              &version{Who: "vpn", Value: clientVersion},
		DeviceID:             deviceID,
		Opaque:               ch.opaque,
		Auth:                 &auth{SSOToken: ssoToken},
	})
	if err != nil {
		return nil, err
	}

	if resp.SessionToken == "" {
		return nil, fmt.Errorf("auth-reply response missing <session-token>")
	}

	if resp.Config == nil || resp.Config.VPNBaseConfig == nil ||
		resp.Config.VPNBaseConfig.ServerCertHash == "" {
		return nil, fmt.Errorf("auth-reply response missing server-cert-hash")
	}

	s := &Session{Token: resp.SessionToken, CertHash: resp.Config.VPNBaseConfig.ServerCertHash}
	if resp.Auth != nil {
		s.Banner = resp.Auth.Banner
	}

	return s, nil
}

func (c Concentrator) postConfigAuth(ctx context.Context, body *configAuth) (*configAuth, error) {
	xmlBody, err := xml.Marshal(body) //#nosec G117
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL, strings.NewReader(string(xmlBody)))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	setHeaders(req)
	c.Log.Debug("config-auth request", "type", body.Type)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	c.Log.Debug("config-auth response", "status", resp.StatusCode, "bytes", len(respBody))

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned %d:\n%s", resp.StatusCode, respBody)
	}

	var ca configAuth
	if err := xml.Unmarshal(respBody, &ca); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	return &ca, nil
}
