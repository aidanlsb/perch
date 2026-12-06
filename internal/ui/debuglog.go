package ui

import (
	"fmt"
	"os"
	"sync"
	"time"
)

const slowCmdThreshold = time.Second

var (
	debugOnce sync.Once
	debugFile *os.File
	debugMu   sync.Mutex
)

func finishSlow(name string, start time.Time) {
	d := time.Since(start)
	if d < slowCmdThreshold {
		return
	}
	debugSlow(name, d)
}

func debugSlow(name string, d time.Duration) {
	f := debugLogFile()
	if f == nil {
		return
	}
	debugMu.Lock()
	defer debugMu.Unlock()
	_, _ = fmt.Fprintf(f, "%s slow %s %s\n", time.Now().Format(time.RFC3339Nano), name, d)
}

func debugLogFile() *os.File {
	debugOnce.Do(func() {
		path := os.Getenv("PERCH_DEBUG_LOG")
		if path == "" {
			return
		}
		f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return
		}
		debugFile = f
	})
	return debugFile
}
