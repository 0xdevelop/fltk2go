// Package appevent 把系统级的重新打开和退出请求交给调用方，不依赖系统托盘。
// 回调在 GUI 线程执行。未注册时，各平台保持原来的窗口关闭和退出行为。
package appevent

import "sync"

var (
	mu              sync.Mutex
	onReopen        func()
	onQuit          func()
	reopenInstalled bool
	quitInstalled   bool
)

// OnReopen 注册重新打开请求。macOS 上点击 Dock 图标时触发，其他平台不会触发。
// 再次调用会替换上一次的回调，传 nil 取消订阅。取消只移除本包安装的处理函数。
func OnReopen(handler func()) {
	mu.Lock()
	onReopen = handler
	installed := reopenInstalled
	if handler != nil {
		reopenInstalled = true
	}
	mu.Unlock()
	if handler != nil {
		installReopen(true)
		return
	}
	if installed {
		installReopen(false)
		mu.Lock()
		reopenInstalled = false
		mu.Unlock()
	}
}

// OnQuit 注册系统退出请求。macOS 上包括应用菜单退出、Dock 退出和系统要求退出，
// 其他平台不会触发。是否退出由回调决定。传 nil 取消订阅，并恢复原来的退出菜单项。
func OnQuit(handler func()) {
	mu.Lock()
	onQuit = handler
	installed := quitInstalled
	if handler != nil {
		quitInstalled = true
	}
	mu.Unlock()
	if handler != nil {
		installQuit(true)
		return
	}
	if installed {
		installQuit(false)
		mu.Lock()
		quitInstalled = false
		mu.Unlock()
	}
}

func reopenHandler() func() {
	mu.Lock()
	defer mu.Unlock()
	return onReopen
}

func quitHandler() func() {
	mu.Lock()
	defer mu.Unlock()
	return onQuit
}
