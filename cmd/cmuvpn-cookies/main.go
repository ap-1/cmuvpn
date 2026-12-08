package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/ap-1/cmuvpn/internal/cli"
	"github.com/ap-1/cmuvpn/internal/sso"
)

func main() {
	verbose := flag.Bool("verbose", false, "enable verbose logging")

	flag.Parse()

	if flag.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: cmuvpn-cookies [-verbose] url")
		os.Exit(2)
	}

	logger := cli.Logger(*verbose)

	creds, err := cli.Credentials(os.Stdin)
	if err != nil {
		log.Fatalf("credentials: %v", err)
	}

	inner, _ := cookiejar.New(nil)
	jar := &recordingJar{CookieJar: inner}
	client := &http.Client{Transport: cli.UATransport{RT: http.DefaultTransport}, Jar: jar}

	params := sso.Params{Client: client, Log: logger, SSOURL: flag.Arg(0), Creds: creds}
	if err := sso.SignIn(context.Background(), params, nil); err != nil {
		log.Fatalf("sso: %v", err)
	}

	if _, err := os.Stdout.WriteString(jar.cookiesTxt(time.Now())); err != nil {
		log.Fatalf("write cookies: %v", err)
	}
}

type setCookies struct {
	url     *url.URL
	cookies []*http.Cookie
}

type recordingJar struct {
	http.CookieJar

	sets []setCookies
}

func (j *recordingJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	j.sets = append(j.sets, setCookies{u, cookies})
	j.CookieJar.SetCookies(u, cookies)
}

type cookieKey struct{ domain, path, name string }

func (j *recordingJar) cookiesTxt(now time.Time) string {
	var order []cookieKey

	lines := map[cookieKey]string{}

	for _, s := range j.sets {
		for _, c := range s.cookies {
			k, line := cookieLine(s.url, c, now)
			if _, ok := lines[k]; !ok {
				order = append(order, k)
			}

			lines[k] = line
		}
	}

	var b strings.Builder
	b.WriteString("# Netscape HTTP Cookie File\n")

	for _, k := range order {
		b.WriteString(lines[k])
	}

	return b.String()
}

// cookieLine returns "" when c deletes the cookie.
func cookieLine(u *url.URL, c *http.Cookie, now time.Time) (cookieKey, string) {
	domain, subdomains := u.Hostname(), "FALSE"
	if c.Domain != "" {
		domain, subdomains = "."+strings.TrimPrefix(c.Domain, "."), "TRUE"
	}

	path := c.Path
	if !strings.HasPrefix(path, "/") {
		path = defaultPath(u.Path)
	}

	k := cookieKey{domain, path, c.Name}

	var expires int64

	switch {
	case c.MaxAge < 0:
		return k, ""
	case c.MaxAge > 0:
		expires = now.Unix() + int64(c.MaxAge)
	case !c.Expires.IsZero():
		if !c.Expires.After(now) {
			return k, ""
		}

		expires = c.Expires.Unix()
	}

	if c.HttpOnly {
		domain = "#HttpOnly_" + domain
	}

	secure := "FALSE"
	if c.Secure {
		secure = "TRUE"
	}

	return k, fmt.Sprintf("%s\t%s\t%s\t%s\t%d\t%s\t%s\n", domain, subdomains, path, secure, expires, c.Name, c.Value)
}

// defaultPath implements RFC 6265 section 5.1.4.
func defaultPath(p string) string {
	i := strings.LastIndex(p, "/")
	if i <= 0 {
		return "/"
	}

	return p[:i]
}
