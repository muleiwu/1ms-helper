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
		Item:     "登录毫秒镜像",
		Desc:     "将引导您配置Docker登录到毫秒镜像，降低您的配置难度",
		Function: View.ServicePage{}.Get,
	},
	{
		Name:     "LogPage",
		Item:     "检查网络",
		Desc:     "将用于检查您的网络与毫秒镜像的连接情况",
		Function: View.LogPage{}.Get,
	},
}
