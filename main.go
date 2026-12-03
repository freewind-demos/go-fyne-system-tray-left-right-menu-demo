// Package main 演示 Fyne 的系统托盘：左键弹出自绘菜单面板，右键弹出系统原生菜单。
package main

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/go-gl/glfw/v3.4/glfw"
)

func main() {
	// 创建应用，托盘类应用不需要主窗口，所有交互都挂在托盘上
	a := app.New()

	// 托盘是桌面平台的扩展能力，需要把 fyne.App 断言成 desktop.App
	dapp, ok := a.(desktop.App)
	if !ok {
		fmt.Println("当前平台不支持系统托盘")
		return
	}

	// 菜单栏图标，用 Fyne 自带的 logo
	dapp.SetSystemTrayIcon(theme.FyneLogo())

	// 右键菜单就是普通的 fyne.Menu，由系统原生弹出
	dapp.SetSystemTrayMenu(rightMenu(a))

	// 左键菜单不是原生菜单，而是一个无边框窗口，里面自己摆菜单项
	panel := leftPanel(a)

	// 设置左键点击时的窗口：无边框窗口在左键点击时会被显示或隐藏
	dapp.SetSystemTrayWindow(panel)

	// 面板默认在屏幕中间，要等 GLFW 初始化完之后再挪到菜单栏下方
	go func() {
		time.Sleep(time.Second)
		fyne.Do(func() { placeUnderTray(panel) })
	}()

	// 没有主窗口，直接进入事件循环，靠菜单里的「退出」结束
	a.Run()
}

// rightMenu 构造右键弹出的原生菜单
func rightMenu(a fyne.App) *fyne.Menu {
	// 禁用状态的菜单项只当标题用，让菜单自带 Fyne 前缀
	header := fyne.NewMenuItem("Fyne · 右键菜单", nil)
	header.Disabled = true

	// 退出项标成 IsQuit，Fyne 就不会在菜单末尾自动追加一个英文的 Quit
	quit := fyne.NewMenuItem("退出", func() { a.Quit() })
	quit.IsQuit = true

	return fyne.NewMenu("",
		header,
		fyne.NewMenuItemSeparator(),
		// 原生菜单的点击回调跑在主线程上，可以直接操作界面
		fyne.NewMenuItem("新建窗口", func() {
			showChildWindow(a)
		}),
		fyne.NewMenuItem("关于", func() {
			dialog.ShowInformation("Fyne · 关于", "右键菜单由操作系统绘制，样式跟随系统", nil)
		}),
		fyne.NewMenuItemSeparator(),
		quit,
	)
}

// leftPanel 构造左键弹出的自绘菜单面板
func leftPanel(a fyne.App) fyne.Window {
	// 无边框窗口：没有标题栏和边框，看起来就像一块浮起来的菜单
	driver := a.Driver().(desktop.Driver)
	panel := driver.CreateSplashWindow()
	panel.Resize(fyne.NewSize(240, 250))

	// 面板里的每一行都是一个扁平按钮，竖排起来就是菜单的样子
	content := container.NewPadded(container.NewVBox(
		widget.NewLabelWithStyle("Fyne · 左键菜单", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewSeparator(),
		rowItem("新建窗口", func() { showChildWindow(a) }),
		rowItem("弹出对话框", func() {
			dialog.ShowInformation("Fyne · 左键菜单", "这个面板是 Fyne 自己画的窗口", panel)
		}),
		rowItem("隐藏面板", func() { panel.Hide() }),
		widget.NewSeparator(),
		rowItem("退出", func() { a.Quit() }),
	))

	panel.SetContent(content)

	// 无边框窗口创建完会自动居中，先显示再立刻隐藏：让窗口真正生成出来，
	// 之后才能用 RequestPosition 把位置改到菜单栏下方
	panel.Show()
	panel.Hide()

	return panel
}

// rowItem 生成一行菜单项：低重要性让按钮去掉边框，看上去更像菜单而不是一组按钮
func rowItem(label string, tapped func()) *widget.Button {
	button := widget.NewButton(label, tapped)
	button.Importance = widget.LowImportance
	button.Alignment = widget.ButtonAlignLeading
	return button
}

// showChildWindow 打开一个普通窗口，证明菜单项真的被点到了
func showChildWindow(a fyne.App) {
	child := a.NewWindow("Fyne · 新建的窗口")
	child.SetContent(container.NewPadded(widget.NewLabel("这个窗口是 Fyne 托盘菜单打开的")))
	child.Resize(fyne.NewSize(320, 160))
	child.Show()
}

// placeUnderTray 把面板挪到屏幕右上角、菜单栏正下方
func placeUnderTray(panel fyne.Window) {
	// 窗口定位是 2.8 才加上的桌面扩展能力
	dwin, ok := panel.(desktop.Window)
	if !ok {
		return
	}

	// Fyne 没有公开屏幕尺寸接口，这里直接问 GLFW 要主显示器的分辨率
	monitor := glfw.GetPrimaryMonitor()
	if monitor == nil {
		return
	}
	mode := monitor.GetVideoMode()

	// GLFW 返回的是物理像素，Fyne 的坐标是逻辑像素，要除以设备缩放比例
	// 注意不能用 Settings().Scale()，那个方法返回的是用户自定义缩放，没设置时是 0
	scale := panel.Canvas().Scale()
	screenWidth := float32(mode.Width) / scale

	// 右边留 12 像素空隙，上边让开菜单栏
	x := int(screenWidth - panel.Canvas().Size().Width - 12)
	dwin.RequestPosition(x, 28)
}
