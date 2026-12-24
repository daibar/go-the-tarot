package main

import "syscall"

// On Linux syscall.Select also returns how many descriptors are ready.
func selectRead(n int, fds *syscall.FdSet, tv *syscall.Timeval) error {
	_, err := syscall.Select(n, fds, nil, nil, tv)
	return err
}
