package tui

import (
	"ncp-lb-monitor/backend/models"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Backend는 TUI가 필요로 하는 백엔드 메서드 인터페이스
type Backend interface {
	GetLoadBalancers() ([]models.LoadBalancerInstance, error)
	GetTargetGroups(loadBalancerInstanceNo string) ([]models.TargetGroup, error)
	GetTargets(targetGroupNo string) ([]models.Target, error)
	GetHealthCheckStatus(targetGroupNo string) ([]models.HealthCheckStatus, error)
	GetHealthCheckIntervalMs() int
}

// TUIApp은 tview 기반 TUI 애플리케이션
type TUIApp struct {
	app     *tview.Application
	pages   *tview.Pages
	backend Backend
	console *Console

	lbList     *LBListView
	targetList *TargetListView
	serverList *ServerListView
}

func NewTUIApp(backend Backend) *TUIApp {
	t := &TUIApp{
		app:     tview.NewApplication(),
		pages:   tview.NewPages(),
		backend: backend,
	}

	t.console = NewConsole(t)
	t.lbList = NewLBListView(t)
	t.targetList = NewTargetListView(t)
	t.serverList = NewServerListView(t)

	t.pages.AddPage("lb", t.lbList.view, true, true)
	t.pages.AddPage("target", t.targetList.view, true, false)
	t.pages.AddPage("server", t.serverList.view, true, false)

	layout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(t.pages, 0, 3, true).
		AddItem(t.console.view, 10, 0, false)

	t.app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyCtrlC {
			t.app.Stop()
			return nil
		}
		switch event.Rune() {
		case 'q':
			t.app.Stop()
			return nil
		case 'c':
			t.console.Clear()
			return nil
		}
		return event
	})

	t.app.SetRoot(layout, true)
	return t
}

func (t *TUIApp) Run() error {
	t.app.SetAfterDrawFunc(func(screen tcell.Screen) {
		t.app.SetAfterDrawFunc(nil)
		t.lbList.Load()
	})
	return t.app.Run()
}

func (t *TUIApp) QueueUpdateDraw(f func()) {
	t.app.QueueUpdateDraw(f)
}

func (t *TUIApp) AddLog(logType, message string) {
	t.console.AddLog(logType, message)
}

func (t *TUIApp) ShowLBList() {
	t.pages.SwitchToPage("lb")
}

func (t *TUIApp) ShowTargetList(lbInstanceNo, lbName string) {
	t.targetList.SetLB(lbInstanceNo, lbName)
	t.pages.SwitchToPage("target")
	t.targetList.Load()
}

func (t *TUIApp) ShowServerList(lbName, targetGroupNo, targetGroupName string) {
	t.serverList.SetTarget(lbName, targetGroupNo, targetGroupName)
	t.pages.SwitchToPage("server")
	t.serverList.Load()
}
