BIN := bin

.PHONY: build test vet fmt clean

build:
	go build -o $(BIN)/kaldera-server ./cmd/kaldera-server
	go build -o $(BIN)/kaldera-controller ./cmd/kaldera-controller

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w ./api ./cmd ./internal

clean:
	rm -rf $(BIN)
