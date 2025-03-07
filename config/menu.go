package config

import (
	"code.rocketnine.space/tslocum/cview"
	"mliev.com/1ms-helper/app/View"
)

type MenuItem struct {
	Name     string
	Item     string
	Desc     string
	Function func(app *cview.Application, pages *cview.Panels) cview.Primitive
}

// 初始化一个数组,并赋值
var MenuConfig = []MenuItem{
	{
		Name:     "Login1MsPage",
		Item:     "登录毫秒镜像",
		Desc:     "将引导您配置Docker登录到毫秒镜像，降低您的配置难度",
		Function: View.Login1MsPage{}.Get,
	},
	{
		Name:     "LogPage",
		Item:     "检查网络",
		Desc:     "将用于检查您的网络与毫秒镜像的连接情况",
		Function: View.CheckNetWorkPage{}.Get,
	},
}
