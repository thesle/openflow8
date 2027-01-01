.PHONY: all build run test clean install uninstall appimage licenses

PREFIX ?= $(HOME)/.local
BINDIR ?= $(PREFIX)/bin
DATADIR ?= $(PREFIX)/share

all: build

build:
	@echo "--- Building OpenFlow8 ---"
	@mkdir -p build/bin
	go build -trimpath -buildvcs=false -ldflags='-buildid=' -o build/bin/openflow8 .
	@echo "Binary written to build/bin/openflow8"

run:
	go run .

test:
	go test ./...

licenses:
	./scripts/generate-licenses.sh

appimage:
	./scripts/build-appimage.sh

clean:
	rm -rf build/bin build/OpenFlow8.AppDir build/dist

install: build
	install -Dm755 build/bin/openflow8 $(DESTDIR)$(BINDIR)/openflow8
	install -Dm644 packaging/io.github.thesle.openflow8.desktop $(DESTDIR)$(DATADIR)/applications/io.github.thesle.openflow8.desktop
	install -Dm644 packaging/openflow8.svg $(DESTDIR)$(DATADIR)/icons/hicolor/scalable/apps/openflow8.svg
	for size in 48 128 256 512; do \
		install -Dm644 packaging/openflow8-$$size.png $(DESTDIR)$(DATADIR)/icons/hicolor/$${size}x$${size}/apps/openflow8.png; \
	done
	@echo "Installed OpenFlow8 to $(DESTDIR)$(BINDIR)/openflow8"

uninstall:
	rm -f $(DESTDIR)$(BINDIR)/openflow8
	rm -f $(DESTDIR)$(DATADIR)/applications/io.github.thesle.openflow8.desktop
	rm -f $(DESTDIR)$(DATADIR)/icons/hicolor/scalable/apps/openflow8.svg
	for size in 48 128 256 512; do \
		rm -f $(DESTDIR)$(DATADIR)/icons/hicolor/$${size}x$${size}/apps/openflow8.png; \
	done
	@echo "Removed OpenFlow8"
