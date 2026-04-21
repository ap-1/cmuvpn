package main

import (
	"crypto/tls"
	"net/http"
)

func newClient() *http.Client {
	return &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{},
		},
	}
}
