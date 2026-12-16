package workbench

import (
	"os/exec"
	"strings"

	"github.com/vivaui/viva/app"
)

func runTitleApplication(start func(*app.Application) error) error { return app.RunApplication(start) }

func nativeTitle(id, initial string) (string, string) {
	if id == "" {
		b, err := exec.Command("xdotool", "search", "--onlyvisible", "--name", initial).Output()
		if err != nil {
			return "", ""
		}
		ids := strings.Fields(string(b))
		if len(ids) != 1 {
			return "", ""
		}
		id = ids[0]
	}
	b, err := exec.Command("xdotool", "getwindowname", id).Output()
	if err != nil {
		return id, ""
	}
	return id, strings.TrimSuffix(string(b), "\n")
}
