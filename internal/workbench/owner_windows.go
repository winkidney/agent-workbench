//go:build windows

package workbench

import "os"

func ownedByMe(os.FileInfo) bool { return true }
