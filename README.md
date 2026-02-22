# qBittorrent Cleaner

A lightweight service that automatically removes torrents from qBittorrent that are no longer tracked by Radarr and/or Sonarr. Runs continuously on a scheduled interval or as a oneshot command.

## Features

- **Parallel Processing**: Checks both Radarr and Sonarr simultaneously
- **Smart Deletion**: Only deletes torrents older than 2 months that don't exist in any configured service
- **Flexible Configuration**: Enable Radarr, Sonarr, or both
- **Dual Mode Operation**: Run as a service or oneshot
- **Structured Logging**: Debug, Info, Warn, and Error levels

## How It Works

1. Connects to qBittorrent and retrieves torrents from configured categories
2. Fetches content from Radarr (movies) and/or Sonarr (TV series) in parallel
3. Compares torrents against all configured services
4. Removes torrents that don't exist in ANY service and are older than 2 months
5. **Service Mode**: Waits for the configured interval and repeats
6. **Oneshot Mode**: Exits after cleanup

## Environment Variables

| Variable | Description | Default | Required |
|----------|-------------|---------|----------|
| `QBITTORRENT_HOST` | qBittorrent URL | - | **Yes** |
| `QBITTORRENT_USERNAME` | qBittorrent username | - | **Yes** |
| `QBITTORRENT_PASSWORD` | qBittorrent password | - | **Yes** |
| `RADARR_HOST` | Radarr URL | - | *One service required* |
| `RADARR_API_KEY` | Radarr API key | - | *One service required* |
| `RADARR_CATEGORY` | qBittorrent category for movies | `radarr` | No |
| `SONARR_HOST` | Sonarr URL | - | *One service required* |
| `SONARR_API_KEY` | Sonarr API key | - | *One service required* |
| `SONARR_CATEGORY` | qBittorrent category for series | `sonarr` | No |
| `CLEAN_INTERVAL_MINUTES` | Minutes between cleanup runs | `60` | No |
| `RUN_ONCE` | Run once and exit | `false` | No |
| `DEBUG` | Enable debug logging | `false` | No |

**Note**: At least one service (Radarr or Sonarr) must be configured. Both can be enabled simultaneously.

## Usage

### Local Execution

#### Both Services
```bash

# Run as service
export QBITTORRENT_HOST="https://qbittorrent.example.com:443"
export QBITTORRENT_USERNAME="admin"
export QBITTORRENT_PASSWORD="your-password"
export RADARR_HOST="https://radarr.example.com"
export RADARR_API_KEY="radarr-api-key"
export SONARR_HOST="https://sonarr.example.com"
export SONARR_API_KEY="sonarr-api-key"
export CLEAN_INTERVAL_MINUTES=30
export RUN_ONCE=false
export DEBUG=true
make run
```

#### Oneshot Mode
It run the app once and shutdown.
```bash
export RUN_ONCE=true
make run
```

### Docker Execution

```bash
# Build image
make docker-build

# Run as service
export QBITTORRENT_PASSWORD="your-password"
export RADARR_HOST="https://radarr.example.com"
export RADARR_API_KEY="radarr-api-key"
export SONARR_HOST="https://sonarr.example.com"
export SONARR_API_KEY="sonarr-api-key"
make docker-run
```

## Modes

### Service Mode (Default)
Runs continuously, executing cleanup at the configured interval.

```bash
export CLEAN_INTERVAL_MINUTES=30
make run
```

### Oneshot Mode
Runs once and exits. Ideal for cron jobs or manual execution.

```bash
export RUN_ONCE=true
make run
```

## Logging

The service uses structured logging with the following levels:

- **DEBUG**: Detailed diagnostic information (enable with `DEBUG=true`)
- **INFO**: General operational messages
- **WARN**: Important notices (e.g., torrents to be deleted)
- **ERROR**: Failures and critical issues

Example output:
```
[INFO] 2024/01/01 12:00:00 qBittorrent Cleaner started in service mode
[INFO] 2024/01/01 12:00:00 Logging into qBittorrent at https://qbittorrent.example.com:443
[INFO] 2024/01/01 12:00:00 Fetching movies from Radarr at https://radarr.example.com
[INFO] 2024/01/01 12:00:00 Fetching series from Sonarr at https://sonarr.example.com
[INFO] 2024/01/01 12:00:01 Found 150 movies in Radarr
[INFO] 2024/01/01 12:00:01 Found 75 series in Sonarr
[INFO] 2024/01/01 12:00:01 Total content items across all services: 225
[WARN] 2024/01/01 12:00:01 Found 3 orphaned torrents to delete
[INFO] 2024/01/01 12:00:01 Successfully deleted 3 torrents
```

## Makefile Commands

```bash
make help                # Show available commands
make build               # Build the Go binary
make run                 # Run the program
make clean               # Remove built binaries
make docker-build        # Build Docker image
make docker-run          # Run in Docker container
```

## Requirements

- Go 1.21+ (for local build)
- Docker (for containerized execution)
- At least one of: Radarr or Sonarr configured

## Project Structure

```
qbittorent-cleaner/
├── internal/
│   ├── logger/          # Structured logging
│   ├── qbittorrent/     # qBittorrent API client
│   ├── radarr/          # Radarr API client
│   └── sonarr/          # Sonarr API client
├── main.go              # Main application logic
├── Dockerfile           # Docker image build
├── Makefile             # Build and run commands
└── README.md            # This file
```
