.PHONY: build run clean docker-build docker-run docker-compose-up docker-compose-down help

BINARY_NAME=qbittorrent-cleaner
DOCKER_IMAGE=qbittorrent-cleaner:latest

help:
	@echo "Available commands:"
	@echo "  make build              - Build the Go binary"
	@echo "  make run                - Run the program"
	@echo "  make clean              - Remove built binaries"
	@echo "  make docker-build       - Build Docker image"
	@echo "  make docker-run         - Run in Docker container"

build:
	go build -o $(BINARY_NAME) main.go

run: build
	./$(BINARY_NAME)

clean:
	rm -f $(BINARY_NAME)

docker-build:
	docker build -t $(DOCKER_IMAGE) .

docker-run:
	docker run --rm \
		-e QBITTORRENT_HOST \
		-e QBITTORRENT_USERNAME \
		-e QBITTORRENT_PASSWORD \
		-e RADARR_HOST \
		-e RADARR_API_KEY \
		-e RADARR_CATEGORY \
		-e SONARR_HOST \
		-e SONARR_API_KEY \
		-e SONARR_CATEGORY \
		-e CLEAN_INTERVAL_MINUTES \
		-e RUN_ONCE \
		-e DEBUG \
		$(DOCKER_IMAGE)
