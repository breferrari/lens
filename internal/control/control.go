// Package control makes sure that one Lens owns the control socket, and that only its user can reach it. Over it, other
// commands ask that Lens for something.
package control

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// ErrRunning means that another Lens has the socket.
var ErrRunning = errors.New("a Lens pane is already running")

// Path is where the socket lives unless the user names another place: in a folder that only they can open.
func Path() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cache, "lens")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	if err := os.Chmod(dir, 0o700); err != nil { // it may have been there already, open to others
		return "", err
	}
	return filepath.Join(dir, "control.sock"), nil
}

// Socket is the control socket, owned until it is closed.
type Socket struct {
	listener net.Listener
	lock     *os.File
}

// Own takes the socket. The lock decides who has it, so two that start together cannot both win,
// and the system drops it when its owner ends in any way. So a socket without a lock is left over from a crash.
func Own(path string) (_ *Socket, err error) {
	lock, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("lock the control socket: %w", err)
	}
	defer func() {
		if err != nil {
			_ = lock.Close() // the first error is the one that matters
		}
	}()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); errors.Is(err, syscall.EWOULDBLOCK) {
		return nil, ErrRunning
	} else if err != nil {
		return nil, fmt.Errorf("lock the control socket: %w", err)
	}
	if err := clear(path); err != nil {
		return nil, err
	}
	was := syscall.Umask(0o177) // so there is no moment in which others could connect
	l, err := net.Listen("unix", path)
	syscall.Umask(was)
	if err != nil {
		return nil, fmt.Errorf("open the control socket: %w", err)
	}
	return &Socket{l, lock}, nil
}

// clear removes a socket that nobody answers. The prototype holds no lock, and LENS_SOCK can name anything,
// so what answers or is not a socket stays.
func clear(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode().Type() != fs.ModeSocket {
		return fmt.Errorf("%s is not a socket, so Lens leaves it alone", path)
	}
	c, err := net.DialTimeout("unix", path, time.Second)
	if err == nil {
		_ = c.Close() // it only had to answer
		return ErrRunning
	}
	if !errors.Is(err, syscall.ECONNREFUSED) {
		return fmt.Errorf("ask who has the control socket: %w", err)
	}
	return os.Remove(path)
}

// Close gives the socket back. The lock file stays, because removing it could take it from the next owner.
func (s *Socket) Close() error {
	err := s.listener.Close()
	if errors.Is(err, net.ErrClosed) { // Serve did it
		err = nil
	}
	return errors.Join(err, s.lock.Close())
}
