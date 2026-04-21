package main

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type configAuth struct {
	XMLName              xml.Name      `xml:"config-auth"`
	Client               string        `xml:"client,attr"`
	Type                 string        `xml:"type,attr"`
	AggregateAuthVersion int           `xml:"aggregate-auth-version,attr"`
	Version              *version      `xml:"version,omitempty"`
	DeviceID             string        `xml:"device-id,omitempty"`
	GroupSelect          string        `xml:"group-select,omitempty"`
	GroupAccess          string        `xml:"group-access,omitempty"`
	SessionID            string        `xml:"session-id,omitempty"`
	SessionToken         string        `xml:"session-token,omitempty"`
	Capabilities         *capabilities `xml:"capabilities,omitempty"`
	Opaque               *opaque       `xml:"opaque,omitempty"`
	Auth                 *auth         `xml:"auth,omitempty"`
	Config               *vpnConfig    `xml:"config,omitempty"`
}

type version struct {
	XMLName xml.Name `xml:"version"`
	Who     string   `xml:"who,attr,omitempty"`
	Value   string   `xml:",chardata"`
}

type capabilities struct {
	XMLName    xml.Name `xml:"capabilities"`
	AuthMethod string   `xml:"auth-method"`
}

type opaque struct {
	XMLName     xml.Name `xml:"opaque"`
	IsFor       string   `xml:"is-for,attr"`
	TunnelGroup string   `xml:"tunnel-group"`
	AuthMethod  string   `xml:"auth-method"`
	ConfigHash  string   `xml:"config-hash"`
}

type auth struct {
	XMLName              xml.Name `xml:"auth"`
	ID                   string   `xml:"id,attr,omitempty"`
	Banner               string   `xml:"banner,omitempty"`
	Message              string   `xml:"message,omitempty"`
	SSOV2Login           string   `xml:"sso-v2-login,omitempty"`
	SSOV2LoginFinal      string   `xml:"sso-v2-login-final,omitempty"`
	SSOV2TokenCookieName string   `xml:"sso-v2-token-cookie-name,omitempty"`
	SSOToken             string   `xml:"sso-token,omitempty"`
}

type vpnConfig struct {
	XMLName       xml.Name       `xml:"config"`
	VPNBaseConfig *vpnBaseConfig `xml:"vpn-base-config,omitempty"`
}

type vpnBaseConfig struct {
	XMLName        xml.Name `xml:"vpn-base-config"`
	ServerCertHash string   `xml:"server-cert-hash,omitempty"`
}

func post(serverURL string, body *configAuth) (*configAuth, error) {
	xmlBody, err := xml.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal: %w", err)
	}

	req, err := http.NewRequest("POST", serverURL, strings.NewReader(string(xmlBody)))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	setAuthHeaders(req)

	resp, err := newClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("server returned %d:\n%s", resp.StatusCode, respBody)
	}

	var ca configAuth
	if err := xml.Unmarshal(respBody, &ca); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}
	return &ca, nil
}
