package workbench

import (
	"encoding/json"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/vivaui/viva/app"
)

func runTitleApplication(start func(*app.Application) error) error { return app.RunApplication(start) }

func nativeTitle(id, initial string) (string, string) {
	if os.Getenv("MOTTY_TITLE_WAYLAND_VALIDATION") == "1" {
		return waylandTitle(id, initial)
	}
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

// The compositor reports the actual xdg-shell surface title. A nonempty app_id
// distinguishes native Wayland views from XWayland windows.
func waylandTitle(id, initial string) (string, string) {
	type node struct {
		ID            int64  `json:"id"`
		Name          string `json:"name"`
		AppID         string `json:"app_id"`
		Nodes         []node `json:"nodes"`
		FloatingNodes []node `json:"floating_nodes"`
	}
	out, err := exec.Command("swaymsg", "-r", "-t", "get_tree").Output()
	if err != nil {
		return id, ""
	}
	var root node
	if json.Unmarshal(out, &root) != nil {
		return id, ""
	}
	var find func(node) (string, string)
	find = func(n node) (string, string) {
		key := strconv.FormatInt(n.ID, 10)
		if n.AppID != "" && ((id == "" && n.Name == initial) || (id != "" && key == id)) {
			return key, n.Name
		}
		for _, child := range n.Nodes {
			if k, name := find(child); k != "" {
				return k, name
			}
		}
		for _, child := range n.FloatingNodes {
			if k, name := find(child); k != "" {
				return k, name
			}
		}
		return "", ""
	}
	return find(root)
}
