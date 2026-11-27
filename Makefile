BIN_FILENAME=test-grpc-rest-gateway

.PHONY: clean build execute

clean:
	rm -rf ./bin

build: clean
	go build -o ./bin/$(BIN_FILENAME) ./cmd

execute: clean build
	./bin/$(BIN_FILENAME)
