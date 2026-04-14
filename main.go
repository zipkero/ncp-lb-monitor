package main

import (
	"fmt"
	"os"

	"ncp-lb-monitor/tui"
)

func main() {
	app := NewApp()
	if err := app.Init(); err != nil {
		fmt.Fprintf(os.Stderr, "초기화 실패: %v\n", err)
		os.Exit(1)
	}

	tuiApp := tui.NewTUIApp(app)
	if err := tuiApp.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "앱 실행 실패: %v\n", err)
		os.Exit(1)
	}
}
