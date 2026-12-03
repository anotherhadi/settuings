package pages

import (
	"strconv"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/anotherhadi/foam/theme"
)

func itoa(n int) string { return strconv.Itoa(n) }

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func onOff(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

type pending struct{ on bool }

func (g *pending) do(cmd tea.Cmd) tea.Cmd {
	if g.on {
		return nil
	}
	g.on = true
	return cmd
}

func (g *pending) clear(msg tea.Msg, page string) {
	if d, ok := msg.(DoneMsg); ok && d.Page == page {
		g.on = false
	}
}

// SpinMsg drives the loader animation while a page is busy.
type SpinMsg struct{}

// SpinTick schedules the next loader frame.
func SpinTick() tea.Cmd {
	return tea.Tick(spinEvery, func(time.Time) tea.Msg { return SpinMsg{} })
}

const spinEvery = 100 * time.Millisecond

var spinFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func spinner() string {
	return theme.Accent().Render(spinFrames[int(time.Now().UnixMilli()/int64(spinEvery/time.Millisecond))%len(spinFrames)])
}
