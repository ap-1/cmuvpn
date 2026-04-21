package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
)

func main() {
	server := flag.String("server", "umvpn.umnet.umich.edu", "server hostname")
	group := flag.String("group", "umvpn-all-traffic", "tunnel group name")
	flag.Parse()

	backend, err := follow(*server)
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not resolve backend: %v\n", err)
		backend = *server
	}
	if backend != *server {
		fmt.Fprintf(os.Stderr, "load balancer: %s -> %s\n", *server, backend)
	}

	serverURL := "https://" + backend + "/"

	fmt.Fprintf(os.Stderr, "phase 1: init (server=%s group=%s)\n", backend, *group)

	initResp, err := post(serverURL, &configAuth{
		Client:               "vpn",
		Type:                 "init",
		AggregateAuthVersion: 2,
		Version:              &version{Who: "vpn", Value: clientVersion},
		DeviceID:             deviceID,
		GroupSelect:          *group,
		GroupAccess:          serverURL,
		Capabilities:         &capabilities{AuthMethod: "single-sign-on-v2"},
	})
	if err != nil {
		die("init auth: %v", err)
	}
	if initResp.Opaque == nil {
		die("init response missing <opaque>")
	}
	if initResp.Auth == nil || initResp.Auth.SSOV2Login == "" {
		die("init response missing <sso-v2-login>")
	}

	ssoURL := initResp.Auth.SSOV2Login
	cookieName := initResp.Auth.SSOV2TokenCookieName
	if cookieName == "" {
		cookieName = "acSamlv2Token"
	}

	fmt.Fprintf(os.Stderr, "phase 1: ok (tunnel-group=%s config-hash=%s)\n",
		initResp.Opaque.TunnelGroup, initResp.Opaque.ConfigHash)

	fmt.Fprintf(os.Stderr, "\nopening browser for SAML login:\n  %s\n", ssoURL)

	fmt.Fprintf(os.Stderr, "\ncomplete authentication, then paste the %s cookie.\n", cookieName)
	fmt.Fprintf(os.Stderr, "(devtools -> application -> cookies -> %s)\n\n", backend)
	fmt.Fprintf(os.Stderr, "%s: ", cookieName)

	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		die("no input")
	}
	token := strings.TrimSpace(scanner.Text())
	if token == "" {
		die("empty token")
	}

	fmt.Fprintf(os.Stderr, "phase 3: finishing auth\n")

	finishResp, err := post(serverURL, &configAuth{
		Client:               "vpn",
		Type:                 "auth-reply",
		AggregateAuthVersion: 2,
		Version:              &version{Who: "vpn", Value: clientVersion},
		DeviceID:             deviceID,
		Opaque:               initResp.Opaque,
		Auth:                 &auth{SSOToken: token},
	})
	if err != nil {
		die("finish auth: %v", err)
	}
	if finishResp.SessionToken == "" {
		die("finish response missing <session-token>")
	}
	if finishResp.Config == nil || finishResp.Config.VPNBaseConfig == nil ||
		finishResp.Config.VPNBaseConfig.ServerCertHash == "" {
		die("finish response missing server-cert-hash")
	}

	sessionToken := finishResp.SessionToken
	certHash := finishResp.Config.VPNBaseConfig.ServerCertHash

	fmt.Fprintf(os.Stderr, "phase 3: ok\n")
	if finishResp.Auth != nil && finishResp.Auth.Banner != "" {
		fmt.Fprintf(os.Stderr, "banner: %s\n", finishResp.Auth.Banner)
	}

	ocPath, err := exec.LookPath("openconnect")
	if err != nil {
		fmt.Fprintf(os.Stderr, "\nopenconnect not in PATH; run manually:\n")
		fmt.Fprintf(os.Stderr, "  openconnect --cookie-on-stdin --servercert %s %s\n",
			certHash, serverURL)
		fmt.Fprintf(os.Stderr, "  then paste this session cookie on stdin when prompted:\n")
		fmt.Fprintf(os.Stderr, "  %s\n", sessionToken)
		os.Exit(0)
	}

	cookieReader, cookieWriter, err := os.Pipe()
	if err != nil {
		die("pipe: %v", err)
	}
	// if your cookie is so large as too fill up the pipe buffer, you should go see a doctor
	if _, err := fmt.Fprintln(cookieWriter, sessionToken); err != nil {
		die("write cookie: %v", err)
	}
	if err := cookieWriter.Close(); err != nil {
		die("close cookie pipe: %v", err)
	}
	// dup2 doesn't exist on some architectures
	if err := syscall.Dup3(int(cookieReader.Fd()), 0, 0); err != nil {
		die("dup cookie pipe: %v", err)
	}
	if err := cookieReader.Close(); err != nil {
		die("close cookie reader: %v", err)
	}
	// the go runtime doesn't really care about stdin
	// and we aren't scanning at this point
	// if anything messes up, bleh

	fmt.Fprintf(os.Stderr, "exec: openconnect -> %s\n", backend)
	err = syscall.Exec(ocPath, []string{
		"openconnect",
		"--cookie-on-stdin",
		"--servercert", certHash,
		serverURL,
	}, os.Environ())
	die("exec openconnect: %v", err)
}
