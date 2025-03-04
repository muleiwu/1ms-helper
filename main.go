package main

import (
	"fmt"
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	"mliev.com/1ms-helper/config"
	"os"
	"strconv"
)

func mainPage(app *tview.Application, pages *tview.Pages) tview.Primitive {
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

func application(index int) {
	app := tview.NewApplication()
	pages := tview.NewPages() // 多页面管理器

	main := mainPage(app, pages)
	pages.AddPage("main", main, true, true)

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

	// 根据 index 参数设置初始显示的页面
	initialPage := "main"
	if index > 0 && index <= len(config.MenuConfig) {
		initialPage = config.MenuConfig[index-1].Name
	}

	//fmt.Println(initialPage)
	pages.SwitchToPage(initialPage)

	if err := app.SetRoot(pages, true).EnableMouse(true).Run(); err != nil {
		panic(err)
	}

}

func main() {
	// 获取命令行参数
	args := os.Args
	index := 0
	if len(args) > 1 {
		fmt.Println("传入的参数:")
		for i, arg := range args[1:] {
			fmt.Printf("参数 %d: %s\n", i+1, arg)
		}
		// 将字符串转换为整数
		num, err := strconv.Atoi(args[1])
		if err != nil {
			num = 0
		}

		index = num
	}

	application(index)
}
