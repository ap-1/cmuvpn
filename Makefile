DESTDIR ?= /
PREFIX  ?= /usr/local

GOFLAGS ?=

.PHONY: all
all: umvpn umvpn-auth umvpn-vpnc-script-plain

.PHONY: umvpn
umvpn:
	go build $(GOFLAGS) -o umvpn ./cmd/umvpn

.PHONY: umvpn-auth
umvpn-auth:
	go build $(GOFLAGS) -o umvpn-auth ./cmd/umvpn-auth

.PHONY: umvpn-vpnc-script-plain
umvpn-vpnc-script-plain:
	go build $(GOFLAGS) -o umvpn-vpnc-script-plain ./cmd/umvpn-vpnc-script-plain

.PHONY: test
test:
	go test ./...

.PHONY: vet
vet:
	go vet ./...

.PHONY: install
install:
	install -Dm755 -t $(DESTDIR)$(PREFIX)/bin/ umvpn
	install -Dm755 -t $(DESTDIR)$(PREFIX)/bin/ umvpn-auth
	install -Dm755 -t $(DESTDIR)$(PREFIX)/bin/ umvpn-vpnc-script-plain
	install -Dm644 -t $(DESTDIR)$(PREFIX)/share/man/man1/ man/umvpn-auth.1
	install -Dm644 -t $(DESTDIR)$(PREFIX)/share/man/man8/ man/umvpn.8
	install -Dm644 -t $(DESTDIR)$(PREFIX)/share/man/man8/ man/umvpn-vpnc-script-plain.8

.PHONY: clean
clean:
	rm -f umvpn umvpn-auth umvpn-vpnc-script-plain

.PHONY: README
README:
	mandoc -Tascii ./man/umvpn-auth.1 | col -b | expand > README
	printf '\n' >> README
	mandoc -Tascii ./man/umvpn.8 | col -b | expand >> README
	printf '\n' >> README
	mandoc -Tascii ./man/umvpn-vpnc-script-plain.8 | col -b | expand >> README
