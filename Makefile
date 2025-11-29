APP_NAME := hexagon
MAIN := main.go
BIN := bin/$(APP_NAME)
SERVICE := test

.PHONY: all build clean run dev

## Run the CLI without building
run:
	go run $(MAIN) init $(SERVICE)

## Build CLI binary (for release)
build:
	go build -o $(BIN) $(MAIN)

## Run CLI in dev mode with env vars
dev:
	APP_ENV=dev go run $(MAIN)

## Remove built binary
clean:
	echo "Cleaning up..."
	rm -f $(BIN)
	rm -rf $(SERVICE)

## Build + Run
all: clean build
	$(BIN) init test


	