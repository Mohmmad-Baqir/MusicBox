package ytdlp

import (
	"os"
	"os/exec"
	"strconv"
)

func prepare(*exec.Cmd) {}

// kill stops the whole process tree: yt-dlp.exe does its work in a child
// process, which would carry on downloading if only the parent were killed.
func kill(p *os.Process) error {
	if exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid)).Run() == nil {
		return nil
	}
	return p.Kill()
}
