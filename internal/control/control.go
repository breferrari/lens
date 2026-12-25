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
	"strconv"
	"syscall"
	"time"

	"github.com/breferrari/lens/internal/core"
)

// ErrRunning means that another Lens has the socket.
var ErrRunning error = core.Elsewhere{}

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
func Own(path string) (*Socket, error) { return Again(path, "") }

// Again is Own after a restart in place. kept is what Keep gave, and means nothing if it is not the lock of this path.
func Again(path, kept string) (_ *Socket, err error) {
	lock := inherited(path+".lock", kept)
	if lock == nil {
		lock, err = os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	}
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

// Keep closes the socket but not its lock, so that no other Lens can start until the program that replaces this one
// has given what it returns to Again.
func (s *Socket) Keep() (string, error) {
	fd, err := syscall.Dup(int(s.lock.Fd())) // the copy has the same lock, and stays open in the next program
	if err != nil {
		return "", errors.Join(fmt.Errorf("keep the control socket: %w", err), s.Close())
	}
	return strconv.Itoa(fd), s.Close()
}

func inherited(path, kept string) *os.File {
	fd, err := strconv.Atoi(kept)
	if err != nil {
		return nil
	}
	var is, want syscall.Stat_t
	if syscall.Fstat(fd, &is) != nil || syscall.Stat(path, &want) != nil || is.Dev != want.Dev || is.Ino != want.Ino {
		return nil
	}
	syscall.CloseOnExec(fd) // for the commands that Lens runs
	return os.NewFile(uintptr(fd), path)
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
