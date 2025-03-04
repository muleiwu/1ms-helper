package View

import (
	"code.rocketnine.space/tslocum/cview"
	"fmt"
	"github.com/rivo/tview"
)

type Login1MsPage struct{}

func (receiver Login1MsPage) Get(app *cview.Application, pages *cview.Panels) cview.Primitive {

	headerView := cview.NewTextView()
	fmt.Fprintln(headerView, "按 Esc 返回")

	bodyView := cview.NewTextView()
	bodyView.SetBorder(true)
	bodyView.SetTitle("实时日志")
	fmt.Fprintln(bodyView, "2023-10-01 10:00:00 系统启动")
	fmt.Fprintln(bodyView, "2023-10-01 10:00:05 服务初始化完成")

	// 组合布局
	flex := cview.NewFlex()
	flex.SetDirection(tview.FlexRow)
	flex.AddItem(headerView, 1, 0, true)
	flex.AddItem(bodyView, 0, 1, false)
	return flex
}
