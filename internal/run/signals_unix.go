//go:build unix

package run

import (
	"os"
	"os/signal"
	"syscall"
)

// installSIGQUITDump restores the terminal, then re-raises SIGQUIT so Go's
// default stack dump still runs.
func installSIGQUITDump(restore func()) {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGQUIT)
	go func() {
		<-ch
		signal.Stop(ch)
		if restore != nil {
			restore()
		}
		signal.Reset(syscall.SIGQUIT)
		p, err := os.FindProcess(os.Getpid())
		if err != nil {
			os.Exit(2)
		}
		_ = p.Signal(syscall.SIGQUIT)
	}()
}
