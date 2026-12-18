package a11y

import "golang.org/x/sys/unix"

func syncDisks() { unix.Sync() }
