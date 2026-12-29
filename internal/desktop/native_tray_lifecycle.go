package desktop

// HUDTrayAppearanceActions optionally adds Guardian modes to the native tray.
// Generic desktop windows keep the existing Show/Hide/Quit behavior.
type HUDTrayAppearanceActions struct {
	Select          func(mode string)
	Show            func()
	Hide            func()
	MascotAvailable bool
}

type nativeTrayLifecycle struct {
	show        func()
	hide        func()
	toggle      func()
	quit        func()
	windowClose func(cancel func())
}

func newNativeTrayLifecycle(isVisible func() bool, showWindow, restoreWindow, focusWindow, hideWindow, quitApp func(), guardian ...HUDTrayAppearanceActions) nativeTrayLifecycle {
	show := func() {
		if len(guardian) > 0 && guardian[0].Show != nil {
			guardian[0].Show()
			return
		}
		showWindow()
		restoreWindow()
		focusWindow()
	}
	hide := func() {
		if len(guardian) > 0 && guardian[0].Hide != nil {
			guardian[0].Hide()
			return
		}
		hideWindow()
	}
	return nativeTrayLifecycle{
		show: show,
		hide: hide,
		toggle: func() {
			if isVisible() {
				hide()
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
