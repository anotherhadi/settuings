package monitor

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// sway cannot mirror an output by itself: wl-mirror shows one output
// fullscreen on another. Each mirror is a detached wl-mirror process, so it
// survives the TUI, and the state is read back from the running processes.
const mirrorTool = "wl-mirror"

var ErrNoMirrorTool = errors.New("wl-mirror is not installed")

type Mirror struct {
	Source, Target string
	PID            int
}

func MirrorInstalled() bool {
	_, err := exec.LookPath(mirrorTool)
	return err == nil
}

func mirrorArgs(source, target string) []string {
	return []string{"--fullscreen-output", target, source}
}

// parseMirror reads the command line of a wl-mirror started by StartMirror.
func parseMirror(args []string) (Mirror, bool) {
	if len(args) == 0 || filepath.Base(args[0]) != mirrorTool {
		return Mirror{}, false
	}
	var m Mirror
	rest := args[1:]
	for i := 0; i < len(rest); i++ {
		switch a := rest[i]; {
		case a == "--fullscreen-output" || a == "-F":
			if i+1 >= len(rest) {
				return Mirror{}, false
			}
			i++
			m.Target = rest[i]
		case strings.HasPrefix(a, "--fullscreen-output="):
			m.Target = strings.TrimPrefix(a, "--fullscreen-output=")
		case strings.HasPrefix(a, "-"):
		default:
			m.Source = a
		}
	}
	return m, m.Source != "" && m.Target != ""
}

func Mirrors() []Mirror {
	dirs, _ := filepath.Glob("/proc/[0-9]*")
	var out []Mirror
	for _, d := range dirs {
		raw, err := os.ReadFile(filepath.Join(d, "cmdline"))
		if err != nil || len(raw) == 0 {
			continue
		}
		m, ok := parseMirror(strings.Split(strings.TrimRight(string(raw), "\x00"), "\x00"))
		if !ok {
			continue
		}
		m.PID, _ = strconv.Atoi(filepath.Base(d))
		out = append(out, m)
	}
	return out
}

// StartMirror shows source on target. A mirror already on target is replaced.
func StartMirror(source, target string) error {
	if !MirrorInstalled() {
		return ErrNoMirrorTool
	}
	if !safeName.MatchString(source) || !safeName.MatchString(target) {
		return fmt.Errorf("unsupported output name %q", source+" "+target)
	}
	if source == target {
		return errors.New("a display cannot mirror itself")
	}
	if err := StopMirror(target); err != nil {
		return err
	}
	cmd := exec.Command(mirrorTool, mirrorArgs(source, target)...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// StopMirror ends every mirror shown on target.
func StopMirror(target string) error {
	for _, m := range Mirrors() {
		if m.Target == target {
			if err := syscall.Kill(m.PID, syscall.SIGTERM); err != nil && !errors.Is(err, syscall.ESRCH) {
				return err
			}
		}
	}
	return nil
}
