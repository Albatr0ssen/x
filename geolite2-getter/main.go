package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	dbDir           = "db"
	stateFileName   = ".geolite2-getter-state"
	defaultInterval = 24 * time.Hour
	httpTimeout     = 5 * time.Minute
)

type DBInfo struct {
	Name         string
	URL          string
	FixedName    string
	StateVersion string
}

type config struct {
	dir      string
	stateDir string
	interval time.Duration
	runOnce  bool
	cityURL  string
	asnURL   string
}

func getConfig() config {
	cityURL := os.Getenv("CITY_DB_URL")
	if cityURL == "" {
		log.Fatal("CITY_DB_URL environment variable is required")
	}

	asnURL := os.Getenv("ASN_DB_URL")
	if asnURL == "" {
		log.Fatal("ASN_DB_URL environment variable is required")
	}

	dir := os.Getenv("DB_DIR")
	if dir == "" {
		dir = dbDir
	}

	stateDir := os.Getenv("STATE_DIR")
	if stateDir == "" {
		stateDir = dir
	}

	intervalStr := os.Getenv("CHECK_INTERVAL")
	var interval time.Duration
	if intervalStr != "" {
		var err error
		interval, err = time.ParseDuration(intervalStr)
		if err != nil {
			log.Fatalf("Invalid CHECK_INTERVAL: %v", err)
		}
	} else {
		interval = defaultInterval
	}

	runOnce := os.Getenv("RUN_ONCE") == "true"

	return config{
		dir:      dir,
		stateDir: stateDir,
		interval: interval,
		runOnce:  runOnce,
		cityURL:  cityURL,
		asnURL:   asnURL,
	}
}

var httpClient = &http.Client{
	Timeout: httpTimeout,
}

func main() {
	cfg := getConfig()

	if err := os.MkdirAll(cfg.dir, 0755); err != nil {
		log.Fatalf("Failed to create directory: %v", err)
	}

	dbs := []DBInfo{
		{
			Name:         "GeoLite2-City",
			URL:          cfg.cityURL,
			FixedName:    "GeoLite2-City.mmdb",
			StateVersion: "city_version",
		},
		{
			Name:         "GeoLite2-ASN",
			URL:          cfg.asnURL,
			FixedName:    "GeoLite2-ASN.mmdb",
			StateVersion: "asn_version",
		},
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	done := make(chan struct{})

	go func() {
		for {
			updated := false
			for i := range dbs {
				changed, err := updateDB(&dbs[i], cfg.dir, cfg.stateDir)
				if err != nil {
					log.Printf("Error updating %s: %v", dbs[i].Name, err)
					continue
				}
				if changed {
					updated = true
				}
			}

			if updated {
				log.Println("Databases updated successfully")
			} else {
				log.Println("No new databases available")
			}

			if cfg.runOnce {
				close(done)
				return
			}

			log.Printf("Next check in %s...", cfg.interval)

			select {
			case <-done:
				return
			case <-time.After(cfg.interval):
			}
		}
	}()

	select {
	case <-sigChan:
		log.Println("Shutting down...")
		close(done)
	case <-done:
	}
}

func updateDB(db *DBInfo, dir, stateDir string) (bool, error) {
	log.Printf("Checking for updates: %s", db.Name)

	stateFilePath := filepath.Join(stateDir, stateFileName)

	state, err := loadState(stateFilePath)
	if err != nil {
		return false, fmt.Errorf("load state: %w", err)
	}

	currentETag := state[db.Name+"_etag"]

	log.Printf("Downloading from: %s", db.URL)

	req, err := http.NewRequest("GET", db.URL, nil)
	if err != nil {
		return false, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("User-Agent", "geolite2-getter/1.0")

	if currentETag != "" {
		req.Header.Set("If-None-Match", currentETag)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotModified {
		log.Printf("%s: already up to date (etag: %s)", db.Name, currentETag)
		return false, nil
	}

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("download failed: %s", resp.Status)
	}

	mmdbData, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, fmt.Errorf("read response: %w", err)
	}

	newETag := resp.Header.Get("ETag")
	if newETag == "" {
		newETag = resp.Header.Get("Last-Modified")
	}

	hash := sha256.Sum256(mmdbData)
	version := hex.EncodeToString(hash[:8])

	fixedPath := filepath.Join(dir, db.FixedName)
	if err := os.WriteFile(fixedPath, mmdbData, 0640); err != nil {
		return false, fmt.Errorf("write file: %w", err)
	}

	state[db.StateVersion] = version
	state[db.Name+"_etag"] = newETag
	if err := saveState(state, stateFilePath); err != nil {
		return false, fmt.Errorf("save state: %w", err)
	}

	log.Printf("%s: updated to %s", db.Name, version)
	return true, nil
}

func loadState(stateFilePath string) (map[string]string, error) {
	state := make(map[string]string)

	data, err := os.ReadFile(stateFilePath)
	if os.IsNotExist(err) {
		return state, nil
	}
	if err != nil {
		return nil, err
	}

	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			state[parts[0]] = parts[1]
		}
	}

	return state, nil
}

func saveState(state map[string]string, stateFilePath string) error {
	var lines []string
	for k, v := range state {
		lines = append(lines, fmt.Sprintf("%s=%s", k, v))
	}

	content := strings.Join(lines, "\n")
	if content == "" {
		content = "\n"
	}

	return os.WriteFile(stateFilePath, []byte(content), 0640)
}
