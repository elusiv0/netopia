package app

import (
	"github.com/elusiv0/netopia/internal/engine"
	"github.com/elusiv0/netopia/internal/network"
)

func (a *App) Reach(packet network.Packet) (engine.ReachResult, error) {
	return a.engine.Reach(packet)
}
