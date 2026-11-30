package workbench

import (
	"bufio"
	"bytes"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// lockHolders maps each lock file in dir to a process that has it open
// (lsof); Codex keeps a thread's lock file open while it holds it.
func lockHolders(dir string) (map[string]int, error) {
	out, err := exec.Command("lsof", "-F", "pn", "+d", dir).Output()
	if err != nil && len(out) == 0 {
		// lsof exits 1 when nothing is open there.
		if _, ok := err.(*exec.ExitError); ok {
			return map[string]int{}, nil
		}
		return nil, err
	}
	held := map[string]int{}
	pid := 0
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "p"):
			pid, _ = strconv.Atoi(line[1:])
		case strings.HasPrefix(line, "n") && strings.HasSuffix(line, ".lock") && pid > 0:
			held[filepath.Base(line[1:])] = pid
		}
	}
	return held, nil
}

// processArgs is the command line of pid, split at spaces.
func processArgs(pid int) []string {
	out, err := exec.Command("ps", "-o", "args=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return nil
	}
	return strings.Fields(string(out))
}

// processList is every process's command line, split at spaces.
func processList() map[int][]string {
	out := map[int][]string{}
	b, err := exec.Command("ps", "-axo", "pid=,args=").Output()
	if err != nil {
		return out
	}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		if pid, err := strconv.Atoi(f[0]); err == nil {
			out[pid] = f[1:]
		}
	}
	return out
}

func endProcess(pid int, force bool) error {
	if force {
		return syscall.Kill(pid, syscall.SIGKILL)
	}
	return syscall.Kill(pid, syscall.SIGTERM)
}
