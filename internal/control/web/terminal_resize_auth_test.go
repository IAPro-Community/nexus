package web

import "testing"

func TestValidTerminalResizeRequest(t *testing.T) {
	for _, tc := range []struct {
		name       string
		isWriter   bool
		rows, cols int
		want       bool
	}{
		{"controller valid", true, 52, 312, true},
		{"viewer cannot resize shared PTY", false, 24, 80, false},
		{"invalid rows", true, 0, 80, false},
		{"invalid cols", true, 24, -1, false},
		{"overflow rows", true, 65536, 80, false},
		{"overflow cols", true, 24, 65536, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := validTerminalResizeRequest(tc.isWriter, tc.rows, tc.cols); got != tc.want {
				t.Fatalf("validTerminalResizeRequest(%t, %d, %d)=%t, want %t", tc.isWriter, tc.rows, tc.cols, got, tc.want)
			}
		})
	}
}

func TestTerminalResizeKeepsLastValidWriterSize(t *testing.T) {
	queue := make(chan [2]int, 1)
	queueTerminalResize(queue, true, 20, 80)
	queueTerminalResize(queue, true, 24, 120)
	queueTerminalResize(queue, false, 40, 180)
	queueTerminalResize(queue, true, 65536, 80)
	select {
	case size := <-queue:
		if size != [2]int{24, 120} {
			t.Fatalf("shared PTY received %v", size)
		}
	default:
		t.Fatal("lost writer resize")
	}
}
