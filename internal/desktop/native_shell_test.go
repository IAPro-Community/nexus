package desktop

import (
	"reflect"
	"testing"
)

func TestNativeTrayLifecycleRestoresHidesTogglesAndQuits(t *testing.T) {
	var visible bool
	var operations []string
	actions := newNativeTrayLifecycle(
		func() bool { return visible },
		func() { operations = append(operations, "show"); visible = true },
		func() { operations = append(operations, "restore") },
		func() { operations = append(operations, "focus") },
		func() { operations = append(operations, "hide"); visible = false },
		func() { operations = append(operations, "quit") },
	)

	actions.show()
	if want := []string{"show", "restore", "focus"}; !reflect.DeepEqual(operations, want) {
		t.Fatalf("show lifecycle=%v, want %v", operations, want)
	}
	operations = nil
	actions.toggle()
	if want := []string{"hide"}; !reflect.DeepEqual(operations, want) {
		t.Fatalf("visible tray click=%v, want %v", operations, want)
	}
	operations = nil
	actions.toggle()
	if want := []string{"show", "restore", "focus"}; !reflect.DeepEqual(operations, want) {
		t.Fatalf("hidden tray click=%v, want %v", operations, want)
	}
	actions.quit()
	if got, want := operations[len(operations)-1], "quit"; got != want {
		t.Fatalf("quit lifecycle last action=%q, want %q", got, want)
	}
}

func TestNativeTrayGuardianActionsAndWindowCloseKeepRecoveryPath(t *testing.T) {
	var operations []string
	guardian := HUDTrayAppearanceActions{
		Show: func() { operations = append(operations, "guardian-show") },
		Hide: func() { operations = append(operations, "guardian-hide") },
	}
	actions := newNativeTrayLifecycle(
		func() bool { return false },
		func() { operations = append(operations, "window-show") },
		func() { operations = append(operations, "restore") },
		func() { operations = append(operations, "focus") },
		func() { operations = append(operations, "window-hide") },
		func() {},
		guardian,
	)

	actions.show()
	actions.hide()
	closeCancelled := false
	actions.windowClose(func() { closeCancelled = true })

	if want := []string{"guardian-show", "guardian-hide", "window-hide"}; !reflect.DeepEqual(operations, want) {
		t.Fatalf("Guardian tray lifecycle=%v, want %v", operations, want)
	}
	if !closeCancelled {
		t.Fatal("closing the window must cancel destruction so the tray can restore it")
	}
}
