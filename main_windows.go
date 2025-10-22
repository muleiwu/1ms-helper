//go:build windows
// +build windows

package main

import (
	"os"

	"golang.org/x/sys/windows"
)

// init 在程序启动时自动执行，启用 Windows 控制台的 ANSI 颜色支持
func init() {
	enableVirtualTerminalProcessing()
}

// enableVirtualTerminalProcessing 启用 Windows 控制台的虚拟终端处理
// 这样可以在 PowerShell 和 cmd 中正常显示 ANSI 颜色代码
func enableVirtualTerminalProcessing() {
	// 获取标准输出文件描述符对应的 Windows 句柄
	handle := windows.Handle(os.Stdout.Fd())

	// 获取当前控制台模式
	var originalMode uint32
	err := windows.GetConsoleMode(handle, &originalMode)
	if err != nil {
		// 无法获取控制台模式，可能不是控制台环境（如重定向输出），静默返回
		return
	}

	// 设置新的控制台模式，启用虚拟终端处理（ANSI 转义序列支持）
	// ENABLE_VIRTUAL_TERMINAL_PROCESSING = 0x0004
	err = windows.SetConsoleMode(handle, originalMode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING)
	if err != nil {
		// 设置失败时静默返回，不影响程序正常运行
		return
	}
}
