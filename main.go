package main

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"time"

	"qbittorrent-cleaner/internal/logger"
	"qbittorrent-cleaner/internal/qbittorrent"
	"qbittorrent-cleaner/internal/radarr"
	"qbittorrent-cleaner/internal/sonarr"
)

// ContentItem represents a media content item (movie or series episode)
// from either Radarr or Sonarr, used for comparing against torrents.
type ContentItem struct {
	Name string
}

type CleanParameter struct {
	QbHost         string
	QbUsername     string
	QbPassword     string
	RadarrHost     string
	RadarrAPIKey   string
	RadarrCategory string
	SonarrHost     string
	SonarrAPIKey   string
	SonarrCategory string
	Log            *logger.Logger
	DryRun         bool
}

// fetchRadarrContent retrieves all movies from Radarr and converts them to ContentItems.
// Returns nil if Radarr is not configured (empty host or API key).
// Each movie's name is extracted from the originalFilePath for torrent matching.
func fetchRadarrContent(radarrHost, radarrAPIKey string, log *logger.Logger) ([]ContentItem, error) {
	if radarrHost == "" || radarrAPIKey == "" {
		log.Info("Radarr not configured, skipping")
		return nil, nil
	}

	log.Info("Fetching movies from Radarr at %s", radarrHost)
	radarrClient := radarr.NewClient(radarrHost, radarrAPIKey)
	movies, err := radarrClient.GetMovies()
	if err != nil {
		return nil, fmt.Errorf("failed to get radarr movies: %w", err)
	}
	log.Info("Found %d movies in Radarr", len(movies))

	var items []ContentItem
	for _, m := range movies {
		items = append(items, ContentItem{Name: m.Name})
	}
	return items, nil
}

// fetchSonarrContent retrieves all TV series episodes from Sonarr and converts them to ContentItems.
// Returns nil if Sonarr is not configured (empty host or API key).
// Episode names are extracted from sceneName, originalFilePath, or path for torrent matching.
func fetchSonarrContent(sonarrHost, sonarrAPIKey string, log *logger.Logger) ([]ContentItem, error) {
	if sonarrHost == "" || sonarrAPIKey == "" {
		log.Info("Sonarr not configured, skipping")
		return nil, nil
	}

	log.Info("Fetching series from Sonarr at %s", sonarrHost)
	sonarrClient := sonarr.NewClient(sonarrHost, sonarrAPIKey)
	series, err := sonarrClient.GetSeries()
	if err != nil {
		return nil, fmt.Errorf("failed to get sonarr series: %w", err)
	}
	log.Info("Found %d series in Sonarr", len(series))

	var items []ContentItem
	for _, s := range series {
		items = append(items, ContentItem{Name: s.Name})
	}
	return items, nil
}

// cleanTorrents performs the main cleanup operation:
// 1. Logs into qBittorrent
// 2. Fetches content from Radarr and Sonarr in parallel
// 3. Compares torrents against content from all configured services
// 4. Deletes torrents older than 2 months that don't exist in any service
// Files are preserved (not deleted from disk).
func cleanTorrents(cp CleanParameter) error {
	log := cp.Log
	qb := qbittorrent.NewClient(cp.QbHost, cp.QbUsername, cp.QbPassword)

	log.Info("Logging into qBittorrent at %s", cp.QbHost)
	if err := qb.Login(); err != nil {
		return fmt.Errorf("qBittorrent login failed: %w", err)
	}
	log.Debug("Successfully logged into qBittorrent")

	// Fetch content from both services in parallel
	var (
		radarrContent []ContentItem
		sonarrContent []ContentItem
		radarrErr     error
		sonarrErr     error
		wg            sync.WaitGroup
	)

	if cp.RadarrHost != "" && cp.RadarrAPIKey != "" {
		wg.Go(func() {
			radarrContent, radarrErr = fetchRadarrContent(cp.RadarrHost, cp.RadarrAPIKey, log)
		})
	}

	if cp.SonarrHost != "" && cp.SonarrAPIKey != "" {
		wg.Go(func() {
			sonarrContent, sonarrErr = fetchSonarrContent(cp.SonarrHost, cp.SonarrAPIKey, log)
		})
	}

	wg.Wait()

	if radarrErr != nil {
		return radarrErr
	}
	if sonarrErr != nil {
		return sonarrErr
	}

	// Build combined content map for fast lookup
	contentMap := make(map[string]bool)
	for _, item := range radarrContent {
		contentMap[item.Name] = true
	}
	for _, item := range sonarrContent {
		contentMap[item.Name] = true
	}

	log.Info("Total content items across all services: %d", len(contentMap))

	// Fetch torrents from configured categories
	var allTorrents []qbittorrent.Movie
	categories := []string{}

	if cp.RadarrHost != "" && cp.RadarrAPIKey != "" && cp.RadarrCategory != "" {
		categories = append(categories, cp.RadarrCategory)
	}
	if cp.SonarrHost != "" && cp.SonarrAPIKey != "" && cp.SonarrCategory != "" {
		categories = append(categories, cp.SonarrCategory)
	}

	if len(categories) == 0 {
		return fmt.Errorf("no categories configured for cleanup")
	}

	for _, category := range categories {
		log.Info("Fetching torrents with category '%s'", category)
		torrents, err := qb.GetTorrentsByCategory(category)
		if err != nil {
			return fmt.Errorf("failed to get torrents for category %s: %w", category, err)
		}
		log.Info("Found %d torrents in category '%s'", len(torrents), category)
		allTorrents = append(allTorrents, torrents...)
	}

	log.Debug("Total torrents to check: %d", len(allTorrents))

	// Compare torrents with content
	log.Debug("Comparing torrents with Radarr/Sonarr content")
	var toDelete []qbittorrent.Movie
	for _, torrent := range allTorrents {
		if !contentMap[torrent.Name] {
			toDelete = append(toDelete, torrent)
			log.Debug("Torrent not in any service: %s", torrent.Name)
		}
	}

	if len(toDelete) == 0 {
		log.Info("No orphaned torrents found")
		return nil
	}

	log.Warn("Found %d orphaned torrents to delete", len(toDelete))
	var hashes []string
	twoMonthsAgo := time.Now().Add(-2 * 30 * 24 * time.Hour).Unix()
	for _, torrent := range toDelete {
		if int64(torrent.AddedOn) < twoMonthsAgo {
			log.Info("Deleting torrent: %s (%s)", torrent.Name, torrent.InfoHash)
			hashes = append(hashes, torrent.InfoHash)
		} else {
			log.Info("Not deleting torrent because it is too recent < 2 months: %s (%s)", torrent.Name, torrent.InfoHash)
		}
	}

	if len(hashes) == 0 {
		log.Info("No torrents old enough to delete (all < 2 months)")
		return nil
	}

	log.Info("Removing %d torrents from qBittorrent", len(hashes))

	if cp.DryRun {
		log.Info("Dry run enabled, skipping actual deletion")
		return nil
	}

	if err := qb.DeleteTorrents(hashes); err != nil {
		return fmt.Errorf("failed to delete torrents: %w", err)
	}

	log.Info("Successfully deleted %d torrents", len(hashes))
	return nil
}

// main is the entry point of the qBittorrent cleaner application.
// It reads configuration from environment variables, validates inputs,
// and runs the cleanup operation either once (oneshot mode) or
// continuously on a scheduled interval (service mode).
func main() {
	qbittorrentHost := getEnv("QBITTORRENT_HOST", "")
	qbittorrentUsername := getEnv("QBITTORRENT_USERNAME", "")
	qbittorrentPassword := getEnv("QBITTORRENT_PASSWORD", "")

	radarrHost := getEnv("RADARR_HOST", "")
	radarrAPIKey := getEnv("RADARR_API_KEY", "")
	radarrCategory := getEnv("RADARR_CATEGORY", "radarr")

	sonarrHost := getEnv("SONARR_HOST", "")
	sonarrAPIKey := getEnv("SONARR_API_KEY", "")
	sonarrCategory := getEnv("SONARR_CATEGORY", "sonarr")

	intervalMinutesStr := getEnv("CLEAN_INTERVAL_MINUTES", "60")
	debugMode := getEnv("DEBUG", "false") == "true"
	runOnce := getEnv("RUN_ONCE", "false") == "true"

	dryRun := getEnv("DRY_RUN", "false") == "true"

	log := logger.New(debugMode)

	intervalMinutes, err := strconv.Atoi(intervalMinutesStr)
	if err != nil || intervalMinutes <= 0 {
		log.Error("Invalid CLEAN_INTERVAL_MINUTES value: %s, using default 60", intervalMinutesStr)
		intervalMinutes = 60
	}

	if qbittorrentHost == "" {
		log.Error("QBITTORRENT_HOST is required")
		os.Exit(1)
	}

	if qbittorrentUsername == "" {
		log.Error("QBITTORRENT_USERNAME is required")
		os.Exit(1)
	}

	if qbittorrentPassword == "" {
		log.Error("QBITTORRENT_PASSWORD is required")
		os.Exit(1)
	}

	if (radarrHost == "" || radarrAPIKey == "") && (sonarrHost == "" || sonarrAPIKey == "") {
		log.Error("At least one service must be configured (RADARR_HOST+RADARR_API_KEY or SONARR_HOST+SONARR_API_KEY)")
		os.Exit(1)
	}

	if runOnce {
		log.Info("qBittorrent Cleaner started in oneshot mode")
	} else {
		log.Info("qBittorrent Cleaner started in service mode")
	}

	if dryRun {
		log.Info("Dry run mode enabled: no torrents will be deleted")
	}

	log.Info("Configuration:")
	log.Info("  qBittorrent Host: %s", qbittorrentHost)
	log.Info("  qBittorrent Username: %s", qbittorrentUsername)

	if radarrHost != "" && radarrAPIKey != "" {
		log.Info("  Radarr Host: %s", radarrHost)
		log.Info("  Radarr Category: %s", radarrCategory)
	} else {
		log.Info("  Radarr: Not configured")
	}

	if sonarrHost != "" && sonarrAPIKey != "" {
		log.Info("  Sonarr Host: %s", sonarrHost)
		log.Info("  Sonarr Category: %s", sonarrCategory)
	} else {
		log.Info("  Sonarr: Not configured")
	}

	if !runOnce {
		log.Info("  Clean Interval: %d minutes", intervalMinutes)
	}
	log.Info("  Debug Mode: %v", debugMode)

	// Run cleanup

	torrentCleanerParameter := CleanParameter{
		QbHost:         qbittorrentHost,
		QbUsername:     qbittorrentUsername,
		QbPassword:     qbittorrentPassword,
		RadarrHost:     radarrHost,
		RadarrAPIKey:   radarrAPIKey,
		RadarrCategory: radarrCategory,
		SonarrHost:     sonarrHost,
		SonarrAPIKey:   sonarrAPIKey,
		SonarrCategory: sonarrCategory,
		Log:            log,
		DryRun:         dryRun,
	}
	log.Info("Running cleanup")
	if err := cleanTorrents(torrentCleanerParameter); err != nil {
		log.Error("Cleanup failed: %v", err)
		os.Exit(1)
	}
	log.Info("Cleanup completed successfully")

	// Exit if oneshot mode, otherwise continue as service
	if runOnce {
		log.Info("Oneshot mode completed, exiting")
		return
	}

	// Service mode: run on schedule
	log.Info("Entering service mode, will run every %d minutes", intervalMinutes)
	ticker := time.NewTicker(time.Duration(intervalMinutes) * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		log.Info("Starting scheduled cleanup")
		if err := cleanTorrents(torrentCleanerParameter); err != nil {
			log.Error("Cleanup failed: %v", err)
		} else {
			log.Info("Scheduled cleanup completed successfully")
		}
	}
}

// getEnv retrieves an environment variable value by key.
// Returns the defaultValue if the environment variable is not set or is empty.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
