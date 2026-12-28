package main

import (
	"context"
	"crypto/tls"
	"flag"
	"log"
	"net/http"
	"net/http/cookiejar"
	"os"

	"github.com/ap-1/cmuvpn/internal/anyconnect"
	"github.com/ap-1/cmuvpn/internal/cli"
	"github.com/ap-1/cmuvpn/internal/record"
	"github.com/ap-1/cmuvpn/internal/sso"
)

func main() {
	server := flag.String("server", "vpn.cmu.edu", "VPN concentrator hostname")
	group := flag.String("group", "Student VPN", "tunnel group name")
	verbose := flag.Bool("verbose", false, "enable verbose logging")
	probe := flag.Bool("probe", false, "credential-free diagnostic: run the pre-credential stages, then exit")

	flag.Parse()

	ctx := context.Background()
	logger := cli.Logger(*verbose)

	tr := &http.Transport{TLSClientConfig: &tls.Config{}}
	jar, _ := cookiejar.New(nil)

	plain, ssoClient := &http.Client{Transport: tr}, &http.Client{Transport: cli.UATransport{RT: tr}, Jar: jar}

	var creds sso.Credentials

	if !*probe {
		var err error
		if creds, err = cli.Credentials(os.Stdin); err != nil {
			log.Fatalf("credentials: %v", err)
		}
	}

	backend, err := anyconnect.Resolve(ctx, plain, *server)
	if err != nil {
		logger.Warn("could not resolve backend", "err", err)

		backend = *server
	}

	if backend != *server {
		logger.Info("resolved backend", "from", *server, "to", backend)
	}

	c := anyconnect.Concentrator{URL: "https://" + backend + "/", Group: *group, HTTP: plain, Log: logger}

	logger.Info("init", "server", backend, "group", *group)

	ch, err := c.Init(ctx)
	if err != nil {
		log.Fatalf("init: %v", err)
	}

	params := sso.Params{
		Client:     ssoClient,
		Log:        logger,
		SSOURL:     ch.URL,
		Backend:    backend,
		CookieName: ch.CookieName,
	}

	if *probe {
		if err := sso.Probe(ctx, params); err != nil {
			log.Fatalf("probe: %v", err)
		}

		logger.Info("init: all pre-credential stages work")

		return
	}

	logger.Info("sso")

	params.Creds = creds

	token, err := sso.Login(ctx, params)
	if err != nil {
		log.Fatalf("sso: %v", err)
	}

	logger.Info("auth-reply")

	sess, err := c.AuthReply(ctx, ch, token)
	if err != nil {
		log.Fatalf("auth-reply: %v", err)
	}

	if sess.Banner != "" {
		logger.Info("banner", "text", sess.Banner)
	}

	if _, err := os.Stdout.Write(record.Encode(sess.CertHash, c.URL, sess.Token)); err != nil {
		log.Fatalf("write handoff: %v", err)
	}

	logger.Info("handed off to cmuvpn")
}
