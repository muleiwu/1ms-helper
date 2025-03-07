package main

import (
	"code.rocketnine.space/tslocum/cview"
	"fmt"
	"github.com/gdamore/tcell/v2"
	"mliev.com/1ms-helper/config"
	"os"
	"strconv"
)

func mainPage(app *cview.Application, pages *cview.Panels) cview.Primitive {
	list := cview.NewList()
	list.Clear()

	list.SetBorder(true)
	list.SetTitle("主菜单")
	list.SetTitleAlign(cview.AlignLeft)

	for i := 0; i < len(config.MenuConfig); i++ {
		item := cview.NewListItem(config.MenuConfig[i].Item)
		item.SetSecondaryText(config.MenuConfig[i].Desc)
		item.SetShortcut(rune('1' + 1))
		item.SetSelectedFunc(func() {
			pages.SetCurrentPanel(config.MenuConfig[i].Name)
		})
		list.AddItem(item)
	}

	item := cview.NewListItem("退出程序")
	item.SetSecondaryText("按 q 退出")
	item.SetShortcut(rune('q'))
	item.SetSelectedFunc(func() {
		app.Stop()
	})
	list.AddItem(item)
	return list
}

func application(index int) {
	fmt.Println(index)

	app := cview.NewApplication()
	defer app.HandlePanic()
	pages := cview.NewPanels() // 多页面管理器

	main := mainPage(app, pages)

	pages.AddPanel("main", main, true, true)
	for i := 0; i < len(config.MenuConfig); i++ {
		f := func() cview.Primitive {
			return config.MenuConfig[i].Function(app, pages)
		}
		pages.AddPanel(config.MenuConfig[i].Name, f(), true, false)
	}

	// 全局快捷键：按 ESC 返回主菜单
	app.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		if event.Key() == tcell.KeyESC {
			pages.SetCurrentPanel("main")
			app.SetFocus(pages)
		}
		return event
	})

	// 根据 index 参数设置初始显示的页面
	initialPage := "main"
	if index > 0 && index <= len(config.MenuConfig) {
		initialPage = config.MenuConfig[index-1].Name
	}

	fmt.Println(initialPage)
	pages.SetCurrentPanel(initialPage)

	app.SetRoot(pages, true)
	app.EnableMouse(true)

	if err := app.Run(); err != nil {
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
