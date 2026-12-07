package engine

import (
	"fmt"

	"github.com/elusiv0/netopia/internal/config"
	"github.com/elusiv0/netopia/internal/network"
)

type Engine struct {
	devices []network.Device
	loader  *config.Loader
}

func NewEngine(loader *config.Loader) (*Engine, error) {
	devices, err := loader.Load()
	if err != nil {
		return nil, fmt.Errorf("load network configs: %w", err)
	}

	return &Engine{
		devices: devices,
		loader:  loader,
	}, nil
}
