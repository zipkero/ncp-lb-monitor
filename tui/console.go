package tui

import (
	"fmt"
	"sync"
	"time"

	"github.com/rivo/tview"
)

const maxLogLines = 50

type logEntry struct {
	timestamp string
	logType   string // "info", "success", "error"
	message   string
}

type Console struct {
	view    *tview.Flex
	content *tview.TextView
	tuiApp  *TUIApp

	logs []logEntry
	mu   sync.Mutex
}

func NewConsole(tuiApp *TUIApp) *Console {
	c := &Console{
		tuiApp:  tuiApp,
		content: tview.NewTextView().SetDynamicColors(true).SetScrollable(true),
	}

	header := tview.NewTextView().
		SetDynamicColors(true).
		SetText("[::b]Console[::-]  [::d](c: 클리어)[::-]")

	c.view = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).
		AddItem(c.content, 0, 1, false)

	return c
}

func (c *Console) AddLog(logType, message string) {
	c.mu.Lock()
	entry := logEntry{
		timestamp: time.Now().Format("15:04:05"),
		logType:   logType,
		message:   message,
	}
	c.logs = append(c.logs, entry)
	if len(c.logs) > maxLogLines {
		c.logs = c.logs[len(c.logs)-maxLogLines:]
	}
	c.mu.Unlock()

	c.tuiApp.QueueUpdateDraw(func() {
		c.render()
	})
}

func (c *Console) Clear() {
	go func() {
		c.mu.Lock()
		c.logs = nil
		c.mu.Unlock()

		c.tuiApp.QueueUpdateDraw(func() {
			c.content.Clear()
		})
	}()
}

func (c *Console) render() {
	c.content.Clear()
	c.mu.Lock()
	logs := make([]logEntry, len(c.logs))
	copy(logs, c.logs)
	c.mu.Unlock()

	for _, entry := range logs {
		color := "white"
		icon := "ℹ"
		switch entry.logType {
		case "success":
			color = "green"
			icon = "✓"
		case "error":
			color = "red"
			icon = "✗"
		}
		fmt.Fprintf(c.content, "[gray][%s][-] [%s]%s %s[-]\n", entry.timestamp, color, icon, entry.message)
	}
	c.content.ScrollToEnd()
}
