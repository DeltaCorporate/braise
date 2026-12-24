package launcher

import (
	"context"
	"crypto/tls"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"syscall"
	"time"
)

// exit is how a process ended, as a shell would report it.
type exit struct{ code int }

type process interface {
	signal(syscall.Signal)
	// kill ends the process and everything it started.
	kill()
	done() <-chan exit
}

type starter func(env []string) (process, error)

type child struct {
	cmd   *exec.Cmd
	group bool
	ended chan exit
}

// command returns a starter for the application.
func command(args []string) starter {
	return func(env []string) (process, error) {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Env = env
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		// Its own group, to clean up after it. Not in a terminal, where it would lose the keyboard.
		group := !isTerminal(os.Stdin)
		cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: group}
		reaper.RLock()
		err := cmd.Start()
		if err == nil {
			mainPID.Store(int64(cmd.Process.Pid))
		}
		reaper.RUnlock()
		if err != nil {
			return nil, err
		}
		c := &child{cmd: cmd, group: group, ended: make(chan exit, 1)}
		go func() {
			err := cmd.Wait()
			code := cmd.ProcessState.ExitCode()
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
					code = 128 + int(ws.Signal())
				}
			}
			c.ended <- exit{code}
		}()
		return c, nil
	}
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && info.Mode()&os.ModeDevice != 0 && f.Name() != os.DevNull && isTTY(f.Fd())
}

func (c *child) signal(s syscall.Signal) { c.cmd.Process.Signal(s) }

func (c *child) kill() {
	if c.group {
		syscall.Kill(-c.cmd.Process.Pid, syscall.SIGKILL)
		return
	}
	c.cmd.Process.Kill()
}

func (c *child) done() <-chan exit { return c.ended }

// prober asks the application whether it is healthy.
type prober func() error

func httpProber(address string) prober {
	client := &http.Client{
		Timeout: 3 * time.Second,
		Transport: &http.Transport{
			DisableKeepAlives: true,
			// The application itself, on this machine: nothing to authenticate, nothing is sent.
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return func() error {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, address, nil)
		if err != nil {
			return err
		}
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		res.Body.Close()
		if res.StatusCode >= 400 {
			return errors.New(res.Status)
		}
		return nil
	}
}
