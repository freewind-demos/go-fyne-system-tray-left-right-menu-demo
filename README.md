## 简介

用 Go 的 GUI 库 [Fyne](https://fyne.io) 在系统菜单栏放一个图标：**左键**弹出一块自己画的菜单面板，**右键**弹出操作系统原生的菜单，两份菜单的内容完全不同。

## 快速开始

### 环境要求

- Go 1.22 或更高版本
- macOS 需要安装 Xcode Command Line Tools（`xcode-select --install`），因为 Fyne 要链接 OpenGL 与 Cocoa

### 运行

```bash
# 下载依赖并直接运行
go run .

# 或者编译成可执行文件再运行
go build -o tray-demo . && ./tray-demo
```

程序启动后没有窗口，只在菜单栏右侧多出一个 Fyne 的蓝色图标。左键点它出现自绘面板，右键点它出现系统菜单；面板和菜单里都有「退出」，点完就结束进程。

## 注意事项

- Fyne 的托盘 API 只有三个方法：`SetSystemTrayIcon`、`SetSystemTrayMenu`、`SetSystemTrayWindow`。它**没有**区分左右键的回调，所以「右键弹原生菜单」用 `SetSystemTrayMenu` 就能实现，而「左键弹另一个菜单」只能靠 `SetSystemTrayWindow` 绑一个无边框窗口自己画。本 Demo 走的就是这条路。
- 无边框窗口（`CreateSplashWindow`）创建时会自动居中。想在显示前把位置改到屏幕右上角，必须先 `Show()` 再 `Hide()` 让窗口真正生成出来，之后 `RequestPosition` 才会生效；否则位置会被随后的居中覆盖。
- Fyne 没有公开屏幕尺寸的接口。Demo 里直接问底层 GLFW 要主显示器的分辨率（`github.com/go-gl/glfw`），拿到的是物理像素，要除以设备缩放比例才能换成 Fyne 的逻辑坐标。缩放比例要用 `canvas.Scale()`，不能用 `Settings().Scale()`：后者返回的是用户自定义缩放，没设置过就是 0，除下去会得到无穷大。
- 托盘图标用的是 `theme.FyneLogo()`。若换成 `theme.NewThemedResource(theme.MenuIcon())` 这类只有线条的主题图标，Fyne 会把它当模板图交给系统，在菜单栏里可能渲染成一片空白。
- 右键菜单的最后一项要标 `IsQuit = true`，否则 Fyne 会在菜单末尾自动补一个英文的 `Quit`，看起来像多了一个重复的退出项。
- 托盘应用没有主窗口，事件循环靠菜单里的「退出」结束。程序本身仍然是一个正常的 macOS 应用，会占用一次 Dock 位。
- 左键面板的定位依赖平台：macOS、X11 上有效；Wayland 下应用无法自己决定窗口位置，面板会出现在系统给的位置。

## 教程

1. Fyne 的托盘能力属于桌面扩展，`fyne.App` 本身没有这些方法，要先断言成 `desktop.App`：

   ```go
   dapp, ok := a.(desktop.App)
   if !ok {
       return // 移动端等平台没有系统托盘
   }
   ```

2. 右键菜单就是一个普通的 `*fyne.Menu`，结构和平常的窗口菜单一样：标题项做成禁用状态的 `MenuItem` 当表头，中间是分隔线和可点击项，点击回调直接跑在主线程上，可以放心操作界面。

3. 左键面板是一个 `desktop.Driver.CreateSplashWindow()` 创建的无边框窗口。它没有标题栏和边框，看起来就像一块浮起来的菜单。面板里每行放一个 `widget.Button`，把 `Importance` 设成 `widget.LowImportance` 去掉按钮边框，`Alignment` 设成 `widget.ButtonAlignLeading` 让文字左对齐，一堆按钮竖排就成了菜单的样子。

4. 把面板交给 `SetSystemTrayWindow` 之后，托盘图标在左键点击时自动切换这个窗口的显示与隐藏，不需要自己写显示逻辑；`SetCloseIntercept(w.Hide)` 也已经被 Fyne 内部设好，点面板的关闭按钮同样是隐藏而不是退出。

5. 位置在窗口首次显示之后才算得准，所以定位放在一个延时一秒钟的 goroutine 里，切回 UI 线程执行：先取主显示器分辨率，除以 `canvas.Scale()` 得到逻辑宽，再从宽度里减掉面板宽度和一点边距，最后 `RequestPosition(x, 28)` 把面板放到菜单栏正下方。

6. 图标、右键原生菜单、左键面板三样东西都挂在同一个 `fyne.App` 上，最后 `a.Run()` 进入事件循环。没有主窗口也没关系，事件循环会一直跑着等托盘交互，直到某个菜单项调用 `a.Quit()`。