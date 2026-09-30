package cache

import (
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/Arvind215271/askito/internal/logger"
)

type Config struct {
	CacheDir string
	TTLDays  int
	MaxFiles int
}

type Manager struct {
	config Config
	logger *logger.Logger
	// Added for testing purposes to simulate write failures
	SaveFunc func(id, filename string, data []byte) error
}

func NewManager(cfg Config, logger *logger.Logger) *Manager {
	return &Manager{config: cfg, logger: logger}
}

func (m *Manager) GetPath(id, filename string) string {
	return filepath.Join(m.config.CacheDir, id, filename)
}

func (m *Manager) Get(id, filename string) ([]byte, error) {
	path := m.GetPath(id, filename)
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return nil, err
	}
	if time.Since(info.ModTime()) > time.Duration(m.config.TTLDays)*24*time.Hour {
		return nil, os.ErrNotExist
	}
	return os.ReadFile(path)
}

func (m *Manager) Save(id, filename string, data []byte) error {
	if m.SaveFunc != nil {
		return m.SaveFunc(id, filename, data)
	}
	dir := filepath.Dir(m.GetPath(id, filename))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(m.GetPath(id, filename), data, 0644)
}

func (m *Manager) VideoKey() string {
	return "metadata." + ".json"
}

func (m *Manager) PlaylistKey() string {
	return "playlist." + ".json"
}

func (m *Manager) SubtitleKey(subType, language, format string) string {
	return "subtitles." + subType + "." + language + "." + format
}

func (m *Manager) SubtitlePath(subType string) string {
	return "subtitles." + subType
}

// Cleanup removes expired and excess cache entries.
//
// Each direct child of the cache directory is treated as one cache entry.
// Cache entries may be either files or directories. Expiration and capacity
// are determined using the modification time of the entry itself.
func (m *Manager) Cleanup() error {
	entries, err := os.ReadDir(m.config.CacheDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}

		return err
	}

	type cacheEntry struct {
		path    string
		modTime time.Time
	}

	var entriesToKeep []cacheEntry

	ttl := time.Duration(
		m.config.TTLDays,
	) * 24 * time.Hour

	now := time.Now()

	for _, entry := range entries {

		path := filepath.Join(m.config.CacheDir, entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}

		if now.Sub(info.ModTime()) > ttl {
			os.RemoveAll(path)
			continue
		}

		entriesToKeep = append(entriesToKeep, cacheEntry{path: path, modTime: info.ModTime()})
	}

	if len(entriesToKeep) > m.config.MaxFiles {
		sort.Slice(entriesToKeep, func(i, j int) bool {
			return entriesToKeep[i].modTime.After(entriesToKeep[j].modTime)
		})

		for i := m.config.MaxFiles; i < len(entriesToKeep); i++ {
			os.RemoveAll(entriesToKeep[i].path)
		}
	}

	return nil
}
