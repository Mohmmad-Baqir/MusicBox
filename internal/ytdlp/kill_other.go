//go:build !windows

package ytdlp

import (
	"os"
	"os/exec"
	"syscall"
)

// prepare gives yt-dlp a process group of its own, so that kill also reaches
// the ffmpeg and Deno processes it starts.
func prepare(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func kill(p *os.Process) error { return syscall.Kill(-p.Pid, syscall.SIGKILL) }
