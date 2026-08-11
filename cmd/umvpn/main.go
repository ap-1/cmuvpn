package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"syscall"

	"codeberg.org/ScottyLabs/umvpn/internal/record"
	"golang.org/x/sys/unix"
)

func main() {
	iface := flag.String("interface", "", "name for the tunnel device")
	vpncScript := flag.String("vpnc-script", "", "openconnect config script (default: openconnect's built-in)")

	flag.Parse()

	raw, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatalf("read stdin: %v", err)
	}

	fields, err := record.Decode(raw, 3)
	if err != nil {
		log.Fatalf("handoff: %v (want certHash, serverURL, sessionToken)", err)
	}

	certHash, serverURL, sessionToken := fields[0], fields[1], fields[2]
	if certHash == "" || serverURL == "" || sessionToken == "" {
		log.Fatalf("empty field in handoff (certHash=%q serverURL=%q sessionToken=%q)",
			certHash, serverURL, sessionToken)
	}

	ocPath, err := exec.LookPath("openconnect")
	if err != nil {
		log.Fatalf("openconnect not found in PATH: %v", err)
	}

	cookieReader, cookieWriter, err := os.Pipe()
	if err != nil {
		log.Fatalf("pipe: %v", err)
	}

	if _, err := fmt.Fprintln(cookieWriter, sessionToken); err != nil {
		log.Fatalf("write cookie: %v", err)
	}

	if err := cookieWriter.Close(); err != nil {
		log.Fatalf("close cookie pipe: %v", err)
	}

	if err := unix.Dup2(int(cookieReader.Fd()), 0); err != nil {
		log.Fatalf("dup cookie pipe onto stdin: %v", err)
	}

	if err := cookieReader.Close(); err != nil {
		log.Fatalf("close cookie reader: %v", err)
	}

	argv := []string{
		"openconnect",
		"--cookie-on-stdin",
		"--servercert", certHash,
	}
	if *vpncScript != "" {
		argv = append(argv, "--script", *vpncScript)
	}

	if *iface != "" {
		argv = append(argv, "-i", *iface)
	}

	argv = append(argv, serverURL)

	err = syscall.Exec(ocPath, argv, os.Environ()) //#nosec G204
	log.Fatalf("exec openconnect: %v", err)
}
