package main

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
)

const vpnTable = "3548343678" // first 8 hex digits of sha256("cmuvpn")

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

func nat(add bool, dev string) {
	op := "-D"
	if add {
		op = "-A"
	}

	for _, bin := range []string{"iptables", "ip6tables"} {
		cmd := exec.Command(bin, "-t", "nat", op, "POSTROUTING", "-o", dev, "-j", "MASQUERADE") //nolint:noctx,gosec
		cmd.Stdout = os.Stderr
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			slog.Error("nat failed", "bin", bin, "op", op, "err", err)
		}
	}
}

func splitIncludes(v6 bool, dev, prefix, gwIIF string) {
	n, err := strconv.Atoi(os.Getenv(prefix))
	if err != nil {
		return
	}

	for i := range n {
		base := fmt.Sprintf("%s_%d_", prefix, i)
		addr := os.Getenv(base + "ADDR")
		masklen := os.Getenv(base + "MASKLEN")

		if addr == "" || masklen == "" {
			slog.Warn("skipping split-include route with missing fields", "index", i)

			continue
		}

		cidr := addr + "/" + masklen

		args := []string{}
		if v6 {
			args = append(args, "-6")
		}

		args = append(args, "route", "replace", cidr, "dev", dev)
		if gwIIF != "" {
			args = append(args, "table", vpnTable)
		}

		ip(false, args...)
		slog.Info("added split-include route", "net", cidr, "dev", dev)
	}
}

func gatewayRules(add, v6 bool, prefix, gwIIF string) {
	n, err := strconv.Atoi(os.Getenv(prefix))
	if err != nil {
		return
	}

	op := "del"
	if add {
		op = "add"
	}

	for i := range n {
		base := fmt.Sprintf("%s_%d_", prefix, i)
		addr := os.Getenv(base + "ADDR")
		masklen := os.Getenv(base + "MASKLEN")

		if addr == "" || masklen == "" {
			continue
		}

		cidr := addr + "/" + masklen

		args := []string{}
		if v6 {
			args = append(args, "-6")
		}

		args = append(args, "rule", op, "iif", gwIIF, "to", cidr, "table", vpnTable, "pref", "99")
		ip(false, args...)
	}
}

func setupPolicyRouting(dev, v4, v6 string) {
	ip(false, "route", "replace", "default", "dev", dev, "table", vpnTable)
	ip(false, "-6", "route", "replace", "default", "dev", dev, "table", vpnTable)
	ip(false, "rule", "add", "oif", dev, "table", vpnTable, "pref", "100")

	if v4 != "" {
		ip(false, "rule", "add", "from", v4, "table", vpnTable, "pref", "101")
	}

	if v6 != "" {
		ip(false, "-6", "rule", "add", "from", v6, "table", vpnTable, "pref", "101")
	}

	slog.Info("installed policy routing", "table", vpnTable, "dev", dev)
}

func teardownPolicyRouting(dev, v4, v6 string) {
	ip(false, "rule", "del", "oif", dev, "table", vpnTable, "pref", "100")

	if v4 != "" {
		ip(false, "rule", "del", "from", v4, "table", vpnTable, "pref", "101")
	}

	if v6 != "" {
		ip(false, "-6", "rule", "del", "from", v6, "table", vpnTable, "pref", "101")
	}

	ip(false, "route", "flush", "table", vpnTable)
	ip(false, "-6", "route", "flush", "table", vpnTable)
	slog.Info("removed policy routing", "table", vpnTable, "dev", dev)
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
			masklen := os.Getenv("INTERNAL_IP4_NETMASKLEN")
			if n, err := strconv.Atoi(masklen); err != nil || n < 0 || n > 32 {
				slog.Warn("missing/invalid INTERNAL_IP4_NETMASKLEN; using /32", "value", masklen)
				masklen = "32"
			}

			cidr := a + "/" + masklen
			ip(true, "addr", "replace", cidr, "dev", dev)
			slog.Info("configured address", "addr", cidr, "dev", dev)
		} else {
			slog.Warn("no INTERNAL_IP4_ADDRESS", "dev", dev)
		}

		if nm := os.Getenv("INTERNAL_IP6_NETMASK"); nm != "" {
			ip(false, "-6", "addr", "replace", nm, "dev", dev)
			slog.Info("configured address", "addr", nm, "dev", dev)
		} else if a := os.Getenv("INTERNAL_IP6_ADDRESS"); a != "" {
			ip(false, "-6", "addr", "replace", a+"/128", "dev", dev)
			slog.Info("configured address", "addr", a+"/128", "dev", dev)
		} else {
			slog.Warn("no INTERNAL_IP6_ADDRESS", "dev", dev)
		}

		gwIIF := os.Getenv("CMUVPN_GATEWAY_IIF")

		splitIncludes(false, dev, "CISCO_SPLIT_INC", gwIIF)
		splitIncludes(true, dev, "CISCO_IPV6_SPLIT_INC", gwIIF)

		if gwIIF != "" {
			gatewayRules(true, false, "CISCO_SPLIT_INC", gwIIF)
			gatewayRules(true, true, "CISCO_IPV6_SPLIT_INC", gwIIF)
			nat(true, dev)
		}

		setupPolicyRouting(dev,
			os.Getenv("INTERNAL_IP4_ADDRESS"),
			os.Getenv("INTERNAL_IP6_ADDRESS"))
	case "disconnect":
		if dev != "" {
			gwIIF := os.Getenv("CMUVPN_GATEWAY_IIF")
			if gwIIF != "" {
				nat(false, dev)
				gatewayRules(false, false, "CISCO_SPLIT_INC", gwIIF)
				gatewayRules(false, true, "CISCO_IPV6_SPLIT_INC", gwIIF)
			}

			teardownPolicyRouting(dev,
				os.Getenv("INTERNAL_IP4_ADDRESS"),
				os.Getenv("INTERNAL_IP6_ADDRESS"))
			ip(false, "route", "flush", "dev", dev)
			ip(false, "-6", "route", "flush", "dev", dev)
			ip(false, "addr", "flush", "dev", dev)
		}
	case "pre-init", "attempt-reconnect", "":
	default:
		slog.Warn("ignoring unknown reason", "reason", reason)
	}
}
