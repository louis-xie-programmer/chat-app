package main

import (
	"chat-app/backend"
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {

	// 初始化 DB
	backend.InitDB()

	// hub
	hub := backend.NewHub()
	go hub.Run()

	// ChatService
	chatSvc := backend.NewChatService(hub)
	// start websocket server immediately (or you can let frontend call StartWebSocketServer)
	chatSvc.StartWebSocketServer()

	// Create application with options
	err := wails.Run(&options.App{
		Title:  "chat-app",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		Bind: []interface{}{
			chatSvc,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
