package web

import (
	"os/exec"
	"runtime"
	"sync"
	"testing"

	"github.com/creack/pty"
	"github.com/gorilla/websocket"

	"github.com/IAPro-Community/nexus/internal/control/registry"
)

func fakeSizeKeeper(enabled bool, size *[2]int) (*terminalSizeKeeper, *[][2]int) {
	applied := &[][2]int{}
	return &terminalSizeKeeper{
		enabled: enabled,
		read:    func() ([2]int, bool) { return *size, size[0] > 0 },
		apply:   func(rows, cols int) { *applied = append(*applied, [2]int{rows, cols}) },
	}, applied
}

func TestTerminalSizeComesBackAfterThePhoneTypes(t *testing.T) {
	size := [2]int{50, 190}
	keeper, applied := fakeSizeKeeper(true, &size)
	keeper.remember()
	size = [2]int{30, 44}
	keeper.restore(false)
	keeper.restore(false)
	if len(*applied) != 1 || (*applied)[0] != [2]int{50, 190} {
		t.Fatalf("applied=%v", *applied)
	}
}

func TestTerminalSizeIsNotOverwrittenWhenAnotherClientTakesOver(t *testing.T) {
	size := [2]int{50, 190}
	keeper, applied := fakeSizeKeeper(true, &size)
	keeper.remember()
	keeper.restore(true)
	desktop, desktopApplied := fakeSizeKeeper(false, &size)
	desktop.remember()
	desktop.restore(false)
	if len(*applied)+len(*desktopApplied) != 0 {
		t.Fatalf("applied=%v desktop=%v", *applied, *desktopApplied)
	}
}

func TestTerminalSizeIsAnnouncedOnceAndNeverInvented(t *testing.T) {
	size := [2]int{}
	keeper, _ := fakeSizeKeeper(true, &size)
	var sent []TerminalMessage
	send := func(v any) error { sent = append(sent, v.(TerminalMessage)); return nil }
	last := keeper.announce([2]int{}, send)
	if len(sent) != 0 {
		t.Fatalf("unknown size was sent: %v", sent)
	}
	size = [2]int{40, 120}
	last = keeper.announce(last, send)
	keeper.announce(last, send)
	if len(sent) != 1 || sent[0].Type != "size" || sent[0].Rows != 40 || sent[0].Cols != 120 {
		t.Fatalf("sent=%v", sent)
	}
}

func TestCurrentTerminalSizeReadsTheRealTerminal(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("reads /proc")
	}
	cmd := exec.Command("sleep", "30")
	tty, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 41, Cols: 133})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait(); _ = tty.Close() }()
	if size, ok := currentTerminalSize(registry.RuntimeSession{PID: cmd.Process.Pid}); !ok || size != [2]int{41, 133} {
		t.Fatalf("size=%v ok=%v", size, ok)
	}
}

func TestWatchingClientIsNeverPromoted(t *testing.T) {
	for _, operation := range []string{"disconnect", "release"} {
		b := &AgentTerminalBroker{agents: make(map[string]*agentTerminalState)}
		desktop, phone := &websocket.Conn{}, &websocket.Conn{}
		b.AttachPassive("agent", phone, &sync.Mutex{})
		if b.Writer("agent") != nil {
			t.Fatal("a watching client must not start as the writer")
		}
		if role := b.Attach("agent", desktop, true, &sync.Mutex{}); role != "CONTROL" {
			t.Fatalf("desktop role=%s", role)
		}
		if operation == "disconnect" {
			b.Detach("agent", desktop)
		} else {
			b.ReleaseControl("agent", desktop)
		}
		if b.Writer("agent") != nil {
			t.Fatalf("%s promoted the watching client", operation)
		}
		if !b.TakeControl("agent", phone) || !b.IsWriter("agent", phone) {
			t.Fatal("an explicit request must still work")
		}
	}
}
