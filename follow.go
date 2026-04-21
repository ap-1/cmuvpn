package main

import (
	"crypto/tls"
	"net/http"
	"net/url"
)

func follow(server string) (string, error) {
	client := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{},
		},
	}

	resp, err := client.Get("https://" + server + "/")
	if err != nil {
		return "", err
	}
	resp.Body.Close()

	if resp.StatusCode/100 == 3 {
		loc := resp.Header.Get("Location")
		if loc != "" {
			u, err := url.Parse(loc)
			if err == nil && u.Host != "" {
				return u.Host, nil
			}
		}
	}
	return server, nil
}
