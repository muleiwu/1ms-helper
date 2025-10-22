//go:build windows
// +build windows

package main

import (
	"syscall"
	"unsafe"
)

const (
	// ENABLE_VIRTUAL_TERMINAL_PROCESSING 启用虚拟终端处理
	ENABLE_VIRTUAL_TERMINAL_PROCESSING = 0x0004
	// STD_OUTPUT_HANDLE 标准输出句柄
	STD_OUTPUT_HANDLE = ^uint32(10) + 1 // -11 & 0xFFFFFFFF
)

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procGetStdHandle   = kernel32.NewProc("GetStdHandle")
	procGetConsoleMode = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode = kernel32.NewProc("SetConsoleMode")
)

// init 在程序启动时自动执行，启用 Windows 控制台的 ANSI 颜色支持
func init() {
	enableVirtualTerminalProcessing()
}

// enableVirtualTerminalProcessing 启用 Windows 控制台的虚拟终端处理
// 这样可以在 PowerShell 和 cmd 中正常显示 ANSI 颜色代码
func enableVirtualTerminalProcessing() {
	// 获取标准输出句柄
	handle, _, _ := procGetStdHandle.Call(uintptr(STD_OUTPUT_HANDLE))
	if handle == 0 || handle == ^uintptr(0) {
		// 无法获取句柄，可能不是控制台环境，静默返回
		return
	}

	// 获取当前控制台模式
	var mode uint32
	ret, _, _ := procGetConsoleMode.Call(handle, uintptr(unsafe.Pointer(&mode)))
	if ret == 0 {
		// 无法获取控制台模式，静默返回
		return
	}

	// 设置新的控制台模式，启用虚拟终端处理
	mode |= ENABLE_VIRTUAL_TERMINAL_PROCESSING
	procSetConsoleMode.Call(handle, uintptr(mode))
}
