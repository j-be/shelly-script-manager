# Variables
BINARY_NAME = shelly-script-manager

# Build target
all: build

build: shelly-script-manager
	go build  -C cli -o ../$(BINARY_NAME) main.go

run: build
	./$(BINARY_NAME)

# Clean target
clean:
	rm -f ./$(BINARY_NAME)

.PHONY: all build run clean
