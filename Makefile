BINARY := jtui
PREFIX ?= /usr/local

build:
	go build -o $(BINARY) .

install:
	install -Dm755 $(BINARY) $(DESTDIR)$(PREFIX)/bin/$(BINARY)

uninstall:
	rm -f $(DESTDIR)$(PREFIX)/bin/$(BINARY)

.PHONY: build install uninstall
