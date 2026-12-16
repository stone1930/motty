package workbench

import (
	"github.com/vivaui/viva/leaks"
	"testing"
)

func runTitleTestMain(m *testing.M) int { return leaks.Main(m) }
