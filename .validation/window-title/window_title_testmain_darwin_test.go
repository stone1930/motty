package workbench

import (
	"github.com/vivaui/viva/leaks"
	"testing"
)

func runTitleTestMain(m *testing.M) int {
	done := make(chan int, 1)
	go func() { done <- leaks.Main(m) }()
	for {
		select {
		case f := <-titleMain:
			f()
		case code := <-done:
			return code
		}
	}
}
