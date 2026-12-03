BINARY_NAME := tic-tac-toe
BUILD_DIR := bin

.PHONY: all build run test clean

all: build

build:
	@mkdir -p $(BUILD_DIR)
	@go build -o $(BUILD_DIR)/$(BINARY_NAME) ./cmd

run:
	@go run ./cmd

test:
	@go test -v ./...

clean:
	@rm -rf $(BUILD_DIR)

