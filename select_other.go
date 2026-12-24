//go:build !linux

package main

import "syscall"

func selectRead(n int, fds *syscall.FdSet, tv *syscall.Timeval) error {
	return syscall.Select(n, fds, nil, nil, tv)
}
