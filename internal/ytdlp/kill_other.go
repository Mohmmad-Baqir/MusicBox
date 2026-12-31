//go:build !windows

package ytdlp

import "os"

func kill(p *os.Process) error { return p.Kill() }
