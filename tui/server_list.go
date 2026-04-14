package tui

import (
	"fmt"
	"sync"
	"time"

	"ncp-lb-monitor/backend/models"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type ServerListView struct {
	tuiApp *TUIApp
	view   *tview.Flex
	table  *tview.Table
	header *tview.TextView
	status *tview.TextView

	lbName          string
	targetGroupNo   string
	targetGroupName string

	servers      []models.Target
	healthStatus []models.HealthCheckStatus

	monitoring bool
	stopCh     chan struct{}
	mu         sync.Mutex
}

func NewServerListView(tuiApp *TUIApp) *ServerListView {
	v := &ServerListView{
		tuiApp: tuiApp,
		table:  tview.NewTable(),
		header: tview.NewTextView().SetDynamicColors(true),
		status: tview.NewTextView().SetDynamicColors(true).SetTextAlign(tview.AlignLeft),
	}

	v.table.
		SetSelectable(true, false).
		SetFixed(1, 0).
		SetBorders(false)

	v.table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape, tcell.KeyBackspace, tcell.KeyBackspace2:
			v.StopMonitoring()
			v.tuiApp.ShowTargetList(v.tuiApp.targetList.lbInstanceNo, v.tuiApp.targetList.lbName)
			return nil
		}
		switch event.Rune() {
		case 'r':
			v.LoadHealth()
			return nil
		case 'm':
			v.ToggleMonitoring()
			return nil
		}
		return event
	})

	v.view = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(v.header, 1, 0, false).
		AddItem(v.table, 0, 1, true).
		AddItem(v.status, 1, 0, false)

	return v
}

func (v *ServerListView) SetTarget(lbName, targetGroupNo, targetGroupName string) {
	v.lbName = lbName
	v.targetGroupNo = targetGroupNo
	v.targetGroupName = targetGroupName
	v.updateHeader()
}

func (v *ServerListView) updateHeader() {
	monitorLabel := "[gray]모니터링: OFF[-]"
	if v.monitoring {
		monitorLabel = "[green]모니터링: ON[-]"
	}
	v.header.SetText(fmt.Sprintf(
		"[::b]%s > %s[::-]  %s  [::d](r: 헬스체크 / m: 모니터링 토글 / Esc: 뒤로)[::-]",
		v.lbName, v.targetGroupName, monitorLabel,
	))
}

func (v *ServerListView) Load() {
	go v.load()
}

func (v *ServerListView) load() {
	v.tuiApp.QueueUpdateDraw(func() {
		v.status.SetText("[yellow]서버 목록 로딩중...[-]")
	})
	v.tuiApp.console.AddLog("info", fmt.Sprintf("서버 목록 조회 시작... (Target: %s)", v.targetGroupNo))

	targets, err := v.tuiApp.backend.GetTargets(v.targetGroupNo)
	if err != nil {
		v.tuiApp.console.AddLog("error", fmt.Sprintf("서버 조회 실패: %v", err))
		v.tuiApp.QueueUpdateDraw(func() {
			v.status.SetText(fmt.Sprintf("[red]서버 조회 실패: %v[-]", err))
		})
		return
	}
	v.tuiApp.console.AddLog("success", fmt.Sprintf("서버 %d개 조회 완료", len(targets)))
	v.tuiApp.QueueUpdateDraw(func() {
		v.servers = targets
		v.render()
		v.status.SetText(fmt.Sprintf("[green]서버 %d개 조회 완료[-]", len(targets)))
	})

	// 초기 헬스체크
	if len(targets) > 0 {
		v.fetchHealth()
	}
}

func (v *ServerListView) LoadHealth() {
	go v.fetchHealth()
}

func (v *ServerListView) fetchHealth() {
	v.tuiApp.console.AddLog("info", "헬스체크 실행...")
	health, err := v.tuiApp.backend.GetHealthCheckStatus(v.targetGroupNo)
	if err != nil {
		v.tuiApp.console.AddLog("error", fmt.Sprintf("헬스체크 실패: %v", err))
		v.tuiApp.QueueUpdateDraw(func() {
			v.status.SetText(fmt.Sprintf("[red]헬스체크 실패: %v[-]", err))
		})
		return
	}
	v.tuiApp.console.AddLog("success", "헬스체크 완료")
	v.tuiApp.QueueUpdateDraw(func() {
		v.healthStatus = health
		v.render()
		v.status.SetText(fmt.Sprintf("[green]헬스체크 완료 (%s)[-]", time.Now().Format("15:04:05")))
	})
}

func (v *ServerListView) ToggleMonitoring() {
	go func() {
		v.mu.Lock()
		if v.monitoring {
			v.StopMonitoring()
			v.mu.Unlock()
			v.tuiApp.console.AddLog("info", "자동 헬스체크 중지")
		} else {
			v.startMonitoring()
			intervalMs := v.tuiApp.backend.GetHealthCheckIntervalMs()
			v.mu.Unlock()
			v.tuiApp.console.AddLog("info", fmt.Sprintf("자동 헬스체크 시작 (%dms 간격)", intervalMs))
		}
		v.tuiApp.QueueUpdateDraw(func() {
			v.updateHeader()
		})
	}()
}

func (v *ServerListView) startMonitoring() {
	v.monitoring = true
	v.stopCh = make(chan struct{})
	intervalMs := v.tuiApp.backend.GetHealthCheckIntervalMs()

	go func() {
		ticker := time.NewTicker(time.Duration(intervalMs) * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-v.stopCh:
				return
			case <-ticker.C:
				v.fetchHealth()
			}
		}
	}()
}

func (v *ServerListView) StopMonitoring() {
	if v.monitoring && v.stopCh != nil {
		close(v.stopCh)
	}
	v.monitoring = false
}

func (v *ServerListView) render() {
	v.table.Clear()

	headers := []string{"#", "서버명", "IP", "포트", "상태", "마지막 체크"}
	for col, h := range headers {
		cell := tview.NewTableCell(h).
			SetTextColor(tcell.ColorYellow).
			SetSelectable(false).
			SetExpansion(1)
		if col == 0 {
			cell.SetExpansion(0)
		}
		v.table.SetCell(0, col, cell)
	}

	for i, srv := range v.servers {
		row := i + 1

		healthCode := srv.HealthCheckStatus.Code
		lastChecked := "-"
		if h := v.findHealth(srv.TargetNo); h != nil {
			healthCode = h.TargetHealthStatus.Code
			if h.LastCheckedTime != "" {
				if t, err := time.Parse("2006-01-02T15:04:05-0700", h.LastCheckedTime); err == nil {
					lastChecked = t.Format("15:04:05")
				} else {
					lastChecked = h.LastCheckedTime
				}
			}
		}

		statusColor, statusText := healthDisplay(healthCode)

		v.table.SetCell(row, 0, tview.NewTableCell(fmt.Sprintf("%d", row)).SetTextColor(tcell.ColorDarkGray).SetExpansion(0))
		v.table.SetCell(row, 1, tview.NewTableCell(srv.TargetName).SetTextColor(tcell.ColorWhite).SetExpansion(1))
		v.table.SetCell(row, 2, tview.NewTableCell(srv.TargetIp).SetExpansion(1))
		v.table.SetCell(row, 3, tview.NewTableCell(fmt.Sprintf("%d", srv.TargetPort)).SetExpansion(1))
		v.table.SetCell(row, 4, tview.NewTableCell(statusText).SetTextColor(statusColor).SetExpansion(1))
		v.table.SetCell(row, 5, tview.NewTableCell(lastChecked).SetTextColor(tcell.ColorDarkGray).SetExpansion(1))
	}

	if len(v.servers) > 0 {
		v.table.Select(1, 0)
	}
}

func (v *ServerListView) findHealth(targetNo string) *models.HealthCheckStatus {
	for _, h := range v.healthStatus {
		if h.TargetNo == targetNo {
			return &h
		}
	}
	return nil
}

func healthDisplay(code string) (tcell.Color, string) {
	switch code {
	case "UP", "HEALTHY":
		return tcell.ColorGreen, "● UP"
	case "DOWN", "UNHEALTHY":
		return tcell.ColorRed, "● DOWN"
	default:
		return tcell.ColorGray, "● " + code
	}
}
