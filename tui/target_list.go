package tui

import (
	"fmt"

	"ncp-lb-monitor/backend/models"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type TargetListView struct {
	tuiApp *TUIApp
	view   *tview.Flex
	table  *tview.Table
	header *tview.TextView
	status *tview.TextView

	lbInstanceNo string
	lbName       string
	targets      []models.TargetGroup
}

func NewTargetListView(tuiApp *TUIApp) *TargetListView {
	v := &TargetListView{
		tuiApp: tuiApp,
		table:  tview.NewTable(),
		header: tview.NewTextView().SetDynamicColors(true),
		status: tview.NewTextView().SetDynamicColors(true).SetTextAlign(tview.AlignLeft),
	}

	v.table.
		SetSelectable(true, false).
		SetFixed(1, 0).
		SetBorders(false)

	v.table.SetSelectedFunc(func(row, column int) {
		if row < 1 || row > len(v.targets) {
			return
		}
		tg := v.targets[row-1]
		v.tuiApp.ShowServerList(v.lbName, tg.TargetGroupNo, tg.TargetGroupName)
	})

	v.table.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Key() {
		case tcell.KeyEscape, tcell.KeyBackspace, tcell.KeyBackspace2:
			v.tuiApp.ShowLBList()
			return nil
		}
		if event.Rune() == 'r' {
			v.Load()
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

func (v *TargetListView) SetLB(lbInstanceNo, lbName string) {
	v.lbInstanceNo = lbInstanceNo
	v.lbName = lbName
	v.header.SetText(fmt.Sprintf("[::b]%s > Target Group 목록[::-]  [::d](r: 새로고침 / Esc: 뒤로 / q: 종료)[::-]", lbName))
}

func (v *TargetListView) Load() {
	go v.load()
}

func (v *TargetListView) load() {
	v.tuiApp.QueueUpdateDraw(func() {
		v.status.SetText("[yellow]로딩중...[-]")
	})
	v.tuiApp.console.AddLog("info", fmt.Sprintf("타겟 그룹 조회 시작... (LB: %s)", v.lbInstanceNo))

	tgs, err := v.tuiApp.backend.GetTargetGroups(v.lbInstanceNo)
	if err != nil {
		v.tuiApp.console.AddLog("error", fmt.Sprintf("타겟 그룹 조회 실패: %v", err))
		v.tuiApp.QueueUpdateDraw(func() {
			v.status.SetText(fmt.Sprintf("[red]타겟 그룹 조회 실패: %v[-]", err))
		})
		return
	}
	v.tuiApp.console.AddLog("success", fmt.Sprintf("타겟 그룹 %d개 조회 완료", len(tgs)))
	v.tuiApp.QueueUpdateDraw(func() {
		v.targets = tgs
		v.render()
		v.status.SetText(fmt.Sprintf("[green]타겟 그룹 %d개 조회 완료[-]", len(tgs)))
	})
}

func (v *TargetListView) render() {
	v.table.Clear()

	headers := []string{"#", "이름", "번호", "프로토콜", "포트", "알고리즘", "헬스체크"}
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

	for i, tg := range v.targets {
		row := i + 1
		healthCheck := fmt.Sprintf("%s:%d", tg.HealthCheckProtocolType.CodeName, tg.HealthCheckPort)

		v.table.SetCell(row, 0, tview.NewTableCell(fmt.Sprintf("%d", row)).SetTextColor(tcell.ColorDarkGray).SetExpansion(0))
		v.table.SetCell(row, 1, tview.NewTableCell(tg.TargetGroupName).SetTextColor(tcell.ColorWhite).SetExpansion(1))
		v.table.SetCell(row, 2, tview.NewTableCell(tg.TargetGroupNo).SetTextColor(tcell.ColorDarkGray).SetExpansion(1))
		v.table.SetCell(row, 3, tview.NewTableCell(tg.TargetGroupProtocolType.CodeName).SetExpansion(1))
		v.table.SetCell(row, 4, tview.NewTableCell(fmt.Sprintf("%d", tg.TargetGroupPort)).SetExpansion(1))
		v.table.SetCell(row, 5, tview.NewTableCell(tg.AlgorithmType.CodeName).SetExpansion(1))
		v.table.SetCell(row, 6, tview.NewTableCell(healthCheck).SetTextColor(tcell.ColorDarkGray).SetExpansion(1))
	}

	if len(v.targets) > 0 {
		v.table.Select(1, 0)
	}
}
