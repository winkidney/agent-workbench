package workbench

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// lockHolders maps each lock file in dir to the process holding its flock,
// read from /proc/locks. Its device numbers are not stat's on every file
// system (btrfs subvolumes), so a lock is matched by inode and kept only if
// the process has that very file open.
func lockHolders(dir string) (map[string]int, error) {
	data, err := os.ReadFile("/proc/locks")
	if err != nil {
		return nil, err
	}
	byInode := parseLocks(string(data))
	files, _ := filepath.Glob(filepath.Join(dir, "*.lock"))
	out := map[string]int{}
	for _, f := range files {
		var st syscall.Stat_t
		if syscall.Stat(f, &st) != nil {
			continue
		}
		for _, pid := range byInode[st.Ino] {
			if hasOpen(pid, f) {
				out[filepath.Base(f)] = pid
				break
			}
		}
	}
	return out, nil
}

// parseLocks reads the exclusive flocks in /proc/locks ("1: FLOCK ADVISORY
// WRITE 4242 00:17:12345 0 EOF") by inode.
func parseLocks(text string) map[uint64][]int {
	out := map[uint64][]int{}
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) < 6 || f[1] != "FLOCK" || f[3] != "WRITE" {
			continue
		}
		dev := strings.Split(f[5], ":")
		ino, e1 := strconv.ParseUint(dev[len(dev)-1], 10, 64)
		pid, e2 := strconv.Atoi(f[4])
		if e1 == nil && e2 == nil {
			out[ino] = append(out[ino], pid)
		}
	}
	return out
}

// hasOpen is whether pid has path open.
func hasOpen(pid int, path string) bool {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	fds, _ := filepath.Glob(fmt.Sprintf("/proc/%d/fd/*", pid))
	for _, fd := range fds {
		if target, err := os.Readlink(fd); err == nil && target == path {
			return true
		}
	}
	return false
}

// processArgs is the command line of pid.
func processArgs(pid int) []string {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return nil
	}
	return strings.Split(string(bytes.TrimRight(data, "\x00")), "\x00")
}

// processList is every process's command line.
func processList() map[int][]string {
	dirs, _ := filepath.Glob("/proc/[0-9]*")
	out := map[int][]string{}
	for _, dir := range dirs {
		if pid, err := strconv.Atoi(filepath.Base(dir)); err == nil {
			if args := processArgs(pid); len(args) > 0 && args[0] != "" {
				out[pid] = args
			}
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
