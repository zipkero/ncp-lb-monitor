package tui

import (
	"fmt"

	"ncp-lb-monitor/backend/models"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type LBListView struct {
	tuiApp *TUIApp
	view   *tview.Flex
	table  *tview.Table
	status *tview.TextView

	lbs []models.LoadBalancerInstance
}

func NewLBListView(tuiApp *TUIApp) *LBListView {
	v := &LBListView{
		tuiApp: tuiApp,
		table:  tview.NewTable(),
		status: tview.NewTextView(),
	}

	v.table.
		SetSelectable(true, false).
		SetFixed(1, 0).
		SetBorders(false)

	v.table.SetSelectedFunc(func(row, column int) {
		if row < 1 || row > len(v.lbs) {
			return
		}
		lb := v.lbs[row-1]
		v.tuiApp.ShowTargetList(lb.LoadBalancerInstanceNo, lb.LoadBalancerName)
	})

	v.table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Rune() == 'r' {
			v.Load()
			return nil
		}
		return event
	})

	v.status.
		SetDynamicColors(true).
		SetTextAlign(tview.AlignLeft)

	header := tview.NewTextView().
		SetDynamicColors(true).
		SetText("[::b]Load Balancer 목록[::-]  [::d](r: 새로고침 / q: 종료)[::-]")

	v.view = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(header, 1, 0, false).
		AddItem(v.table, 0, 1, true).
		AddItem(v.status, 1, 0, false)

	return v
}

func (v *LBListView) Load() {
	go v.load()
}

func (v *LBListView) load() {
	v.tuiApp.QueueUpdateDraw(func() {
		v.status.SetText("[yellow]로딩중...[-]")
	})
	v.tuiApp.console.AddLog("info", "LB 목록 조회 시작...")

	lbs, err := v.tuiApp.backend.GetLoadBalancers()
	if err != nil {
		v.tuiApp.console.AddLog("error", fmt.Sprintf("LB 조회 실패: %v", err))
		v.tuiApp.QueueUpdateDraw(func() {
			v.status.SetText(fmt.Sprintf("[red]LB 조회 실패: %v[-]", err))
		})
		return
	}
	v.tuiApp.console.AddLog("success", fmt.Sprintf("LB %d개 조회 완료", len(lbs)))
	v.tuiApp.QueueUpdateDraw(func() {
		v.lbs = lbs
		v.render()
		v.status.SetText(fmt.Sprintf("[green]LB %d개 조회 완료[-]", len(lbs)))
	})
}

func (v *LBListView) render() {
	v.table.Clear()

	headers := []string{"#", "이름", "인스턴스 번호", "타입", "상태", "도메인"}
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

	for i, lb := range v.lbs {
		row := i + 1
		statusColor := getStatusColor(lb.LoadBalancerInstanceStatus.Code)

		v.table.SetCell(row, 0, tview.NewTableCell(fmt.Sprintf("%d", row)).SetTextColor(tcell.ColorDarkGray).SetExpansion(0))
		v.table.SetCell(row, 1, tview.NewTableCell(lb.LoadBalancerName).SetTextColor(tcell.ColorWhite).SetExpansion(1))
		v.table.SetCell(row, 2, tview.NewTableCell(lb.LoadBalancerInstanceNo).SetTextColor(tcell.ColorDarkGray).SetExpansion(1))
		v.table.SetCell(row, 3, tview.NewTableCell(lb.LoadBalancerType.CodeName).SetExpansion(1))
		v.table.SetCell(row, 4, tview.NewTableCell(lb.LoadBalancerInstanceStatus.CodeName).SetTextColor(statusColor).SetExpansion(1))
		v.table.SetCell(row, 5, tview.NewTableCell(lb.LoadBalancerDomain).SetTextColor(tcell.ColorDarkGray).SetExpansion(1))
	}

	if len(v.lbs) > 0 {
		v.table.Select(1, 0)
	}
}

func getStatusColor(code string) tcell.Color {
	switch code {
	case "USED", "RUNNING":
		return tcell.ColorGreen
	case "CREATING", "CHANGING":
		return tcell.ColorYellow
	default:
		return tcell.ColorRed
	}
}
