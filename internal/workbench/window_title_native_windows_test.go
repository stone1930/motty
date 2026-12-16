//go:build windows

package workbench

import (
	"fmt"
	"os"
	"testing"
	"time"
	"unsafe"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"golang.org/x/sys/windows"
	layoutcore "motty/internal/workspace"
)

// TestWindowsNativeActiveSessionWindowTitle verifies the actual HWND, not
// merely the workbench's computed label or a headless host's window list.
// Run only on the fork's validation branch with a Windows desktop available.
func TestWindowsNativeActiveSessionWindowTitle(t *testing.T) {
	state, _, _, shell := liveSession(t)
	state.tabTitleMode = tabTitleTerminal
	first := state.deck.ActiveWorkspace()
	product := fmt.Sprintf("Motty title validation %d", os.Getpid())
	initial := state.WindowTitle(product)
	user32 := windows.NewLazySystemDLL("user32.dll")
	find := user32.NewProc("FindWindowW")
	getText := user32.NewProc("GetWindowTextW")
	getPID := user32.NewProc("GetWindowThreadProcessId")
	visible := user32.NewProc("IsWindowVisible")
	title, err := windows.UTF16PtrFromString(initial)
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	err = app.RunApplication(func(application *app.Application) error {
		window, err := application.OpenWindow(app.Config{
			Title: initial, Class: "Motty.NativeTitleValidation", Width: 500, Height: 320,
			WindowMode: app.WindowCustomTitlebar, TitlebarHeight: TitlebarHeight,
			Paint: func(*gfx.Canvas, gfx.Size) {},
		}, nil)
		if err != nil {
			return err
		}
		state.SetWindowTitleControl(product, window.SetTitle)
		go func() {
			defer application.Quit()
			validate := func() error {
				var hwnd uintptr
				for deadline := time.Now().Add(8 * time.Second); time.Now().Before(deadline); {
					hwnd, _, _ = find.Call(0, uintptr(unsafe.Pointer(title)))
					if hwnd != 0 {
						break
					}
					time.Sleep(20 * time.Millisecond)
				}
				if hwnd == 0 {
					return fmt.Errorf("no native HWND found for %q", initial)
				}
				var pid uint32
				getPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
				if pid != uint32(os.Getpid()) {
					return fmt.Errorf("HWND belongs to pid %d, expected %d", pid, os.Getpid())
				}
				if shown, _, _ := visible.Call(hwnd); shown == 0 {
					return fmt.Errorf("native HWND is not visible")
				}
				waitTitle := func(want string) error {
					var got string
					for deadline := time.Now().Add(8 * time.Second); time.Now().Before(deadline); {
						var buf [512]uint16
						n, _, _ := getText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
						got = windows.UTF16ToString(buf[:n])
						if got == want {
							t.Logf("GetWindowTextW: %s", got)
							return nil
						}
						time.Sleep(20 * time.Millisecond)
					}
					return fmt.Errorf("native title = %q, want %q", got, want)
				}
				var second layoutcore.WorkspaceID
				steps := []struct {
					run  func()
					want string
				}{
					{func() { shell.say("\x1b]2;project-alpha\x07"); state.Wake() }, "project-alpha - " + product},
					{func() {
						id, _, err := state.deck.Create("project-beta")
						if err == nil {
							second = id
							state.Wake()
						}
					}, "project-beta - " + product},
					{func() { state.Click(hitTabList.At(int(first))) }, "project-alpha - " + product},
					{func() { state.Click(hitTabList.At(int(second))) }, "project-beta - " + product},
				}
				if err := waitTitle(initial); err != nil {
					return err
				}
				for _, step := range steps {
					if !application.Delivery().Post(step.run) {
						return fmt.Errorf("cannot post window event")
					}
					if err := waitTitle(step.want); err != nil {
						return err
					}
				}
				return nil
			}
			result <- validate()
		}()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatal("native window loop exited before title validation completed")
	}
}
