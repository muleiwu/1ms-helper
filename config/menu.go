package config

import (
	"github.com/rivo/tview"
	"mliev.com/1ms-helper/app/View"
)

type MenuItem struct {
	Name     string
	Item     string
	Desc     string
	Function func(app *tview.Application, pages *tview.Pages) tview.Primitive
}

// 初始化一个数组,并赋值
var MenuConfig = []MenuItem{
	{
		Name:     "ServicePage",
		Item:     "启动服务",
		Desc:     "进入服务管理界面",
		Function: View.ServicePage{}.Get,
	},
	{
		Name:     "LogPage",
		Item:     "查看日志",
		Desc:     "显示实时日志",
		Function: View.LogPage{}.Get,
	},
}
