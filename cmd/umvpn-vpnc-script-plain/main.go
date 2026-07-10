package main

import (
	"log/slog"
	"os"
	"os/exec"
)

func ip(fatal bool, args ...string) {
	cmd := exec.Command("ip", args...) //nolint:noctx,gosec
	cmd.Stdout = os.Stderr

	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		slog.Error("ip failed", "args", args, "err", err)

		if fatal {
			os.Exit(1)
		}
	}
}

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey && len(groups) == 0 {
				return slog.Attr{}
			}
			return a
		},
	})))

	reason := os.Getenv("reason")
	dev := os.Getenv("TUNDEV")

	switch reason {
	case "connect", "reconnect":
		if dev == "" {
			slog.Error("no TUNDEV in environment")
			os.Exit(1)
		}

		ip(true, "link", "set", "dev", dev, "up")

		if mtu := os.Getenv("INTERNAL_IP4_MTU"); mtu != "" {
			ip(false, "link", "set", "dev", dev, "mtu", mtu)
		}

		if a := os.Getenv("INTERNAL_IP4_ADDRESS"); a != "" {
			slog.Info("ignoring server netmask; using /32",
				"netmask", os.Getenv("INTERNAL_IP4_NETMASK"),
				"netmasklen", os.Getenv("INTERNAL_IP4_NETMASKLEN"))
			ip(true, "addr", "replace", a+"/32", "dev", dev)
			slog.Info("configured address", "addr", a, "dev", dev)
		} else {
			slog.Warn("no INTERNAL_IP4_ADDRESS", "dev", dev)
		}

		if a := os.Getenv("INTERNAL_IP6_ADDRESS"); a != "" {
			ip(false, "-6", "addr", "replace", a+"/128", "dev", dev)
			slog.Info("configured address", "addr", a, "dev", dev)
		} else {
			slog.Warn("no INTERNAL_IP6_ADDRESS", "dev", dev)
		}

	case "disconnect":
		if dev != "" {
			ip(false, "addr", "flush", "dev", dev)
		}

	case "pre-init", "attempt-reconnect", "":

	default:
		slog.Warn("ignoring unknown reason", "reason", reason)
	}
}
