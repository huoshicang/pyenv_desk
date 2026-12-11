package main

import (
	"embed"
	goruntime "runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "pyenv desk",
		Width:     980,
		Height:    660,
		MinWidth:  560,
		MinHeight: 420,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 244, G: 244, B: 246, A: 1},
		OnStartup:        app.startup,
		Menu:             buildMenu(app),
		Mac: &mac.Options{
			TitleBar:   mac.TitleBarHiddenInset(),
			Appearance: mac.DefaultAppearance,
		},
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}

// buildMenu replaces Wails' default menu, whose "Full Screen" item points at an
// unimplemented selector. This provides a working fullscreen item plus the
// standard App/Edit menus (so Cmd+Q, copy/paste keep working).
func buildMenu(app *App) *menu.Menu {
	var accel *keys.Accelerator
	if goruntime.GOOS == "darwin" {
		accel = keys.Combo("f", keys.ControlKey, keys.CmdOrCtrlKey)
	} else {
		accel = keys.CmdOrCtrl("f")
	}

	view := menu.SubMenu("视图", menu.NewMenuFromItems(
		menu.Text("切换全屏", accel, func(*menu.CallbackData) {
			app.ToggleFullscreen()
		}),
	))
	window := menu.SubMenu("窗口", menu.NewMenuFromItems(
		menu.Text("最小化", keys.CmdOrCtrl("m"), func(*menu.CallbackData) {
			app.minimise()
		}),
		menu.Text("缩放", nil, func(*menu.CallbackData) {
			app.toggleMaximise()
		}),
	))

	return menu.NewMenuFromItems(
		menu.AppMenu(),
		menu.EditMenu(),
		view,
		window,
	)
}
