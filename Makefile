DESTDIR ?= /
PREFIX  ?= /usr/local

.PHONY: all
all: umvpn

.PHONY: umvpn
umvpn:
	go build $(GOFLAGS) -o umvpn

.PHONY: install
install: all
	install -Dm755 umvpn   -t ${DESTDIR}${PREFIX}/bin/
	install -Dm644 umvpn.8 -t ${DESTDIR}${PREFIX}/share/man/man8/

.PHONY: clean
clean:
	rm -f umvpn

README: umvpn.8
	mandoc -Tascii ./umvpn.8 | col -b | expand > README
