package desktop

type nativeTrayLifecycle struct {
	show        func()
	hide        func()
	toggle      func()
	quit        func()
	windowClose func(cancel func())
}

func newNativeTrayLifecycle(isVisible func() bool, showWindow, restoreWindow, focusWindow, hideWindow, quitApp func()) nativeTrayLifecycle {
	show := func() {
		showWindow()
		restoreWindow()
		focusWindow()
	}
	return nativeTrayLifecycle{
		show: show,
		hide: hideWindow,
		toggle: func() {
			if isVisible() {
				hideWindow()
				return
			}
			show()
		},
		quit: quitApp,
		windowClose: func(cancel func()) {
			hideWindow()
			cancel()
		},
	}
}
