BINARY=gopboard

all: build

build:
	CGO_ENABLED=1 go build -o $(BINARY) main.go

install:
	cp gopboard.plist ~/Library/LaunchAgents/gopboard.plist
	sed -i '' 's|__BINARY_PATH__|$(CURDIR)/$(BINARY)|g' ~/Library/LaunchAgents/gopboard.plist
	launchctl unload ~/Library/LaunchAgents/gopboard.plist 2>/dev/null || true
	launchctl load ~/Library/LaunchAgents/gopboard.plist

uninstall:
	launchctl unload ~/Library/LaunchAgents/gopboard.plist 2>/dev/null || true
	rm -f ~/Library/LaunchAgents/gopboard.plist

clean:
	rm -f $(BINARY)
