package main

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"mliev.com/1ms-helper/config"
)

func main() {
	app := tview.NewApplication()
	pages := tview.NewPages() // 多页面管理器

	// 主菜单页面
	mainMenu := func() tview.Primitive {
		list := tview.NewList()
		list.SetBorder(true).SetTitle("主菜单").SetTitleAlign(tview.AlignLeft)

		for i := 0; i < len(config.MenuConfig); i++ {
			list.AddItem(config.MenuConfig[i].Item, config.MenuConfig[i].Desc, rune('1'+i), func() {
				pages.SwitchToPage(config.MenuConfig[i].Name) // 跳转到日志页面
			})
		}
		list.AddItem("退出程序", "按 q 退出", 'q', func() {
			app.Stop()
		})
		return list
	}

	// 添加所有页面
	pages.AddPage("main", mainMenu(), true, true)

	for i := 0; i < len(config.MenuConfig); i++ {

		f := func() tview.Primitive {
			return config.MenuConfig[i].Function(app, pages)
		}
		pages.AddPage(config.MenuConfig[i].Name, f(), true, false)
	}

	// 全局快捷键：按 ESC 返回主菜单
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyESC {
			pages.SwitchToPage("main")
		}
		return event
	})

	if err := app.SetRoot(pages, true).EnableMouse(true).Run(); err != nil {
		panic(err)
	}
}
