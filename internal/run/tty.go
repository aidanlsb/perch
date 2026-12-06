package run

import (
	"fmt"
	"os"
	"sync"

	"golang.org/x/term"
)

func saveTTY(in, out *os.File) func() {
	var inState, outState *term.State
	if in != nil {
		if fd := int(in.Fd()); term.IsTerminal(fd) {
			inState, _ = term.GetState(fd)
		}
	}
	if out != nil {
		if fd := int(out.Fd()); term.IsTerminal(fd) {
			outState, _ = term.GetState(fd)
		}
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			if in != nil && inState != nil {
				_ = term.Restore(int(in.Fd()), inState)
			}
			if out != nil && outState != nil {
				_ = term.Restore(int(out.Fd()), outState)
			}
			if out != nil {
				fmt.Fprint(out, "\x1b[?1049l\x1b[?25h\x1b[0m")
			}
		})
	}
}
