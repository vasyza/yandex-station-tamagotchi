BINARY := station-tamagotchi
PKG    := ./cmd/station-tamagotchi

.PHONY: test vet build-arm64 clean

test:
	go test -race ./...

vet:
	GOOS=linux GOARCH=arm64 go vet ./...

build-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o $(BINARY) $(PKG)

clean:
	rm -f $(BINARY)
