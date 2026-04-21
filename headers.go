package main

import "net/http"

func setAuthHeaders(req *http.Request) {
	req.Header.Set("User-Agent", defaultUserAgent)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Encoding", "identity")
	req.Header.Set("X-Transcend-Version", "1")
	req.Header.Set("X-Aggregate-Auth", "1")
	req.Header.Set("X-Support-HTTP-Auth", "true")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
}
