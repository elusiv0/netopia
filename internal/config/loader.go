package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/elusiv0/netopia/internal/network"
)

type Loader struct {
	configDir string
}

func NewLoader(configDir string) *Loader {
	return &Loader{
		configDir: configDir,
	}
}

func (l *Loader) Load() ([]network.Device, error) {
	entries, err := os.ReadDir(l.configDir)
	if err != nil {
		return nil, fmt.Errorf("read config directory %q: %w", l.configDir, err)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	var devices []network.Device

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		path := filepath.Join(l.configDir, entry.Name())

		file, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("open config file %q: %w", path, err)
		}

		parsed, parseErr := Parse(file)
		closeErr := file.Close()

		if parseErr != nil {
			return nil, fmt.Errorf("parse config file %q: %w", path, parseErr)
		}

		if closeErr != nil {
			return nil, fmt.Errorf("close config file %q: %w", path, closeErr)
		}

		devices = append(devices, parsed...)
	}

	return devices, nil
}
