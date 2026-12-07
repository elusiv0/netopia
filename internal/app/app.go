package app

import "github.com/elusiv0/netopia/internal/engine"

type App struct {
	engine *engine.Engine
}

func New(networkEngine *engine.Engine) *App {
	return &App{
		engine: networkEngine,
	}
}
