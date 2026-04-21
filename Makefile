.POSIX:

umvpn: client.go const.go follow.go headers.go main.go utils.go xml.go go.mod
	go build -o umvpn

install: umvpn


.PHONY: install
