package View

import (
	"code.rocketnine.space/tslocum/cview"
	"fmt"
	"github.com/gdamore/tcell/v2"
)

type LogPage struct{}

func (receiver LogPage) Get(app *cview.Application, pages *cview.Panels) cview.Primitive {
	textView := cview.NewTextView()
	textView.SetTitle("实时日志")
	textView.SetBorder(true)

	fmt.Fprintln(textView, "2023-10-01 10:00:00 系统启动")
	fmt.Fprintln(textView, "2023-10-01 10:00:05 服务初始化完成")

	// 添加返回按钮
	button := cview.NewButton("返回主菜单")
	button.SetSelectedFunc(func() {
		pages.ShowPanel("main")
	})
	button.SetTitleColor(tcell.ColorWhite)
	button.SetTitle("返回主菜单")
	button.SetBorder(true)
	button.SetTitle("操作")

	// 组合布局
	flex := cview.NewFlex()
	flex.SetDirection(cview.FlexRow)
	flex.AddItem(textView, 0, 1, false)
	flex.AddItem(button, 1, 0, true)
	return flex
}
