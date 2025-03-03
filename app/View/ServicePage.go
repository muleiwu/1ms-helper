package View

import (
	"github.com/rivo/tview"
	"time"
)

type ServicePage struct{}

func (receiver ServicePage) Get(app *tview.Application, pages *tview.Pages) tview.Primitive {
	modal := tview.NewModal()
	modal.SetText("正在启动服务...")
	modal.AddButtons([]string{"取消", "确定"})
	modal.SetDoneFunc(func(buttonIndex int, buttonLabel string) {
		if buttonLabel == "确定" {
			// 模拟服务启动（异步）
			go func() {
				time.Sleep(2 * time.Second)
				app.QueueUpdateDraw(func() {
					modal.SetText("[green]服务已启动！")
					time.Sleep(1 * time.Second)
					pages.SwitchToPage("main") // 返回主菜单
				})
			}()
		} else {
			pages.SwitchToPage("main") // 返回主菜单
		}
	})
	return modal
}
