package View

import (
	"fmt"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type LogPage struct{}

func (receiver LogPage) Get(app *tview.Application, pages *tview.Pages) tview.Primitive {
	textView := tview.NewTextView()
	textView.SetBorder(true).SetTitle("实时日志")
	fmt.Fprintln(textView, "2023-10-01 10:00:00 系统启动")
	fmt.Fprintln(textView, "2023-10-01 10:00:05 服务初始化完成")

	// 添加返回按钮
	button := tview.NewButton("返回主菜单").SetSelectedFunc(func() {
		pages.SwitchToPage("main")
	}).SetTitleColor(tcell.ColorWhite).SetTitle("返回主菜单")
	button.SetBorder(true).SetTitle("操作")

	// 组合布局
	flex := tview.NewFlex().SetDirection(tview.FlexRow)
	flex.AddItem(textView, 0, 1, false)
	flex.AddItem(button, 1, 0, true)
	return flex
}
