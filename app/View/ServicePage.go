package View

import (
	"code.rocketnine.space/tslocum/cview"
	"time"
)

type ServicePage struct{}

func (receiver ServicePage) Get(app *cview.Application, pages *cview.Panels) cview.Primitive {
	modal := cview.NewModal()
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
					pages.ShowPanel("main") // 返回主菜单
				})
			}()
		} else {
			pages.ShowPanel("main") // 返回主菜单
		}
	})
	return modal
}
