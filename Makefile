.PHONY: build run clean docker-build docker-run docker-compose-up docker-compose-down help

BINARY_NAME=qbittorrent-cleaner
DOCKER_IMAGE=qbittorrent-cleaner:latest
BUILD_PATH=build

help:
	@echo "Available commands:"
	@echo "  make build              - Build the Go binary"
	@echo "  make run                - Run the program"
	@echo "  make clean              - Remove built binaries"
	@echo "  make docker-build       - Build Docker image"
	@echo "  make docker-run         - Run in Docker container"

build:
	mkdir -p $(BUILD_PATH)
	go build -o $(BUILD_PATH)/$(BINARY_NAME) main.go

run: build
	./$(BUILD_PATH)/$(BINARY_NAME)

clean:
	rm -f $(BUILD_PATH)/$(BINARY_NAME)

docker-build:
	docker build -t $(DOCKER_IMAGE) .

docker-run:
	docker run --rm \
		--env-file=.env.local \
		$(DOCKER_IMAGE)
