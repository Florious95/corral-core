//go:build unix && !darwin

package agyname

import "golang.org/x/sys/unix"

func eventOpenFlags() int { return unix.O_RDONLY | unix.O_NONBLOCK | unix.O_CLOEXEC | unix.O_NOFOLLOW }
