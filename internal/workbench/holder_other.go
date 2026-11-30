//go:build !linux && !darwin

package workbench

import "errors"

var errNoHolders = errors.New("not supported on this system")

// lockHolders is not available here: the page keeps "close it there".
func lockHolders(string) (map[string]int, error) { return nil, errNoHolders }

func processArgs(int) []string { return nil }

func processList() map[int][]string { return nil }

func endProcess(int, bool) error { return errNoHolders }
