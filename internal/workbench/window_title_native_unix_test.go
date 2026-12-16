//go:build linux || darwin

package workbench

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	layoutcore "motty/internal/workspace"
)

// Probe the native window rather than the application model or headless host.
func TestUnixNativeActiveSessionWindowTitle(t *testing.T) {
	state, _, _, shell := liveSession(t)
	state.tabTitleMode = tabTitleTerminal
	first := state.deck.ActiveWorkspace()
	product := fmt.Sprintf("Motty title validation %d", os.Getpid())
	initial := state.WindowTitle(product)
	result := make(chan error, 1)
	err := runTitleApplication(func(application *app.Application) error {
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
				var id string
				waitTitle := func(want string) error {
					var got string
					for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
						reply := make(chan [2]string, 1)
						if !application.Delivery().Post(func() {
							next, title := nativeTitle(id, initial)
							reply <- [2]string{next, title}
						}) {
							return fmt.Errorf("cannot query window on event loop")
						}
						select {
						case value := <-reply:
							if id == "" {
								id = value[0]
							}
							got = value[1]
						case <-time.After(3 * time.Second):
							return fmt.Errorf("native event loop did not answer")
						}
						if id != "" && got == want {
							t.Logf("native window %s: %s", id, got)
							return nil
						}
						time.Sleep(50 * time.Millisecond)
					}
					return fmt.Errorf("native title = %q, want %q (window %q)", got, want, id)
				}
				if err := waitTitle(initial); err != nil {
					return err
				}
				var second layoutcore.WorkspaceID
				steps := []struct {
					run  func()
					want string
				}{
					{func() { shell.say("\x1b]2;project-alpha\x07"); state.Wake() }, "project-alpha - " + product},
					{func() {
						i, _, err := state.deck.Create("project-beta")
						if err == nil {
							second = i
							state.Wake()
						}
					}, "project-beta - " + product},
					{func() { state.Click(hitTabList.At(int(first))) }, "project-alpha - " + product},
					{func() { state.Click(hitTabList.At(int(second))) }, "project-beta - " + product},
				}
				for _, step := range steps {
					if !application.Delivery().Post(step.run) {
						return fmt.Errorf("cannot post event")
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
		t.Fatal("native event loop exited before validation")
	}
}
