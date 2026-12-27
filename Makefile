.PHONY: build test fmt vet clean

BINARY := hint

build:
	go build -o $(BINARY) ./src

test:
	go test ./...

fmt:
	gofmt -w ./src

vet:
	go vet ./...

clean:
	rm -f $(BINARY)
