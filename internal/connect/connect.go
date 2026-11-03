// Package connect implements "apanel connect": it runs the panel on a server for the length of
// an SSH session, without installing it.
//
//  1. uploads the panel binary (by default itself) to a private temporary directory on the server
//  2. runs it in session mode, listening on a Unix socket only the SSH user can open
//  3. forwards a local port to that socket and opens the panel in the browser, logging in
//     with a one-time token
//  4. on exit (Ctrl+C, closed terminal, dropped connection) removes everything it created
//
// It drives the system ssh, so ~/.ssh/config, keys, the agent and jump hosts work as usual.
package connect

import (
	"apanel/internal/webui"
	"compress/gzip"
	"context"
	"crypto/rand"
	"debug/elf"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const usage = `Usage: apanel connect [options] [user@]host

Runs apanel on the server over SSH for as long as this command runs, and opens it in
the browser. Stop it with Ctrl+C. Nothing is installed, nothing listens on the network.

By default this binary uploads itself; a server with another CPU needs --binary.

Options:
`

// sshExitConnectionLost is the status ssh exits with when the connection fails
const sshExitConnectionLost = 255

type options struct {
	sudo        bool
	binary      string
	localPort   int
	noBrowser   bool
	sshPort     string
	identity    string
	sshOptions  []string
	destination string
}

type repeated []string

func (r *repeated) String() string     { return strings.Join(*r, ", ") }
func (r *repeated) Set(v string) error { *r = append(*r, v); return nil }

func parseArgs(args []string) (*options, error) {
	o := &options{}
	fs := flag.NewFlagSet("connect", flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprint(fs.Output(), usage)
		fs.PrintDefaults()
	}
	fs.BoolVar(&o.sudo, "sudo", false, "run the panel as root (asks for the sudo password on the server): shows other users' processes and crontabs, socket owners, Docker...")
	fs.StringVar(&o.binary, "binary", "", "upload this panel binary instead of this one, e.g. one built for the server's CPU")
	fs.IntVar(&o.localPort, "local-port", 0, "local port of the tunnel (default: a free port)")
	fs.BoolVar(&o.noBrowser, "no-browser", false, "print the login link instead of opening the browser")
	fs.StringVar(&o.sshPort, "p", "", "SSH port of the server")
	fs.StringVar(&o.identity, "i", "", "SSH identity file")
	fs.Var((*repeated)(&o.sshOptions), "o", "SSH option, like ssh -o (can be repeated)")
	if err := fs.Parse(args); err != nil {
		return nil, err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return nil, errors.New("expected one destination")
	}
	o.destination = fs.Arg(0)
	return o, nil
}

// Main runs the subcommand and returns the exit status.
func Main(args []string) int {
	o, err := parseArgs(args)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "apanel connect:", err)
		return 2
	}

	// Ctrl+C before the panel runs cancels the current step. Once it runs, ssh gets it too.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()

	s := &session{options: o}
	status, err := s.run(ctx)
	s.cleanup()
	if err != nil {
		if ctx.Err() != nil {
			fmt.Fprintln(os.Stderr, "Interrupted, cleaned up")
			return 130
		}
		fmt.Fprintln(os.Stderr, "apanel connect:", err)
		return 1
	}
	return status
}

type session struct {
	*options
	work      string
	control   string
	remoteDir string
}

// ssh returns an ssh command using the shared connection.
func (s *session) ssh(ctx context.Context, args ...string) *exec.Cmd {
	base := []string{"-o", "ControlPath=" + s.control}
	if s.sshPort != "" {
		base = append(base, "-p", s.sshPort)
	}
	if s.identity != "" {
		base = append(base, "-i", s.identity)
	}
	for _, o := range s.sshOptions {
		base = append(base, "-o", o)
	}
	cmd := exec.CommandContext(ctx, "ssh", append(base, args...)...)
	cmd.Stderr = os.Stderr
	return cmd
}

// output runs a command on the server and returns its trimmed output.
func (s *session) output(ctx context.Context, command string) (string, error) {
	out, err := s.ssh(ctx, s.destination, command).Output()
	return strings.TrimSpace(string(out)), err
}

func (s *session) run(ctx context.Context) (int, error) {
	if s.binary == "" && webui.Embedded() == nil {
		return 0, errors.New("This binary does not embed the frontend, build it with build.sh")
	}
	if _, err := exec.LookPath("ssh"); err != nil {
		return 0, errors.New("ssh is required")
	}

	// The control socket path must be short, XDG_RUNTIME_DIR is short and private
	runtimeDir := os.Getenv("XDG_RUNTIME_DIR")
	if runtimeDir == "" {
		runtimeDir = os.TempDir()
	}
	var err error
	if s.work, err = os.MkdirTemp(runtimeDir, "apanel-connect."); err != nil {
		return 0, err
	}
	s.control = filepath.Join(s.work, "ssh")

	// One connection for everything, so that authentication happens once
	fmt.Fprintf(os.Stderr, "Connecting to %s...\n", s.destination)
	master := s.ssh(ctx, "-o", "ControlMaster=yes", "-o", "ControlPersist=yes", "-fN", s.destination)
	master.Stdin = os.Stdin
	if err := master.Run(); err != nil {
		return 0, fmt.Errorf("can't connect to %s: %w", s.destination, err)
	}

	machine, err := s.output(ctx, "uname -m")
	if err != nil {
		return 0, fmt.Errorf("can't detect the server's CPU: %w", err)
	}
	arch, err := goArch(machine)
	if err != nil {
		return 0, err
	}
	binary, err := s.pickBinary(arch, machine)
	if err != nil {
		return 0, err
	}

	if s.remoteDir, err = s.output(ctx, "mktemp -d /tmp/apanel.XXXXXX"); err != nil {
		return 0, fmt.Errorf("can't create a temporary directory on the server: %w", err)
	}
	if !regexp.MustCompile(`^/tmp/apanel\.[A-Za-z0-9]+$`).MatchString(s.remoteDir) {
		bad := s.remoteDir
		s.remoteDir = ""
		return 0, fmt.Errorf("unexpected temporary directory on the server: %q", bad)
	}

	if err := s.upload(ctx, binary); err != nil {
		return 0, err
	}

	// Through a file, not the command line: other users of the server can see command lines
	token, err := newToken()
	if err != nil {
		return 0, err
	}
	write := s.ssh(ctx, s.destination, fmt.Sprintf("umask 077 && cat > '%s/token'", s.remoteDir))
	write.Stdin = strings.NewReader(token + "\n")
	if err := write.Run(); err != nil {
		return 0, fmt.Errorf("can't send the login token: %w", err)
	}

	if s.localPort == 0 {
		if s.localPort, err = freePort(); err != nil {
			return 0, err
		}
	}
	panelURL := fmt.Sprintf("http://127.0.0.1:%d/", s.localPort)
	loginURL := panelURL + "api/auth/token?token=" + token

	openerCtx, stopOpener := context.WithCancel(ctx)
	defer stopOpener()
	go s.openWhenReady(openerCtx, panelURL, loginURL)

	return s.runPanel(ctx, panelURL)
}

// pickBinary returns the binary to upload: this one if it runs on the server, otherwise --binary.
func (s *session) pickBinary(arch, machine string) (string, error) {
	if s.binary != "" {
		if err := checkBinary(s.binary, arch); err != nil {
			return "", err
		}
		return s.binary, nil
	}
	if runtime.GOARCH != arch {
		return "", fmt.Errorf("the server's CPU is %s and this binary is built for %s: "+
			"pass --binary with apanel built for the server (GOARCH=%s ./build.sh)", machine, runtime.GOARCH, arch)
	}
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	if dynamic, err := isDynamic(self); err == nil && dynamic {
		fmt.Fprintln(os.Stderr, "Warning: this binary is dynamically linked and may not start on the server, build it with build.sh")
	}
	return self, nil
}

func (s *session) upload(ctx context.Context, binary string) error {
	f, err := os.Open(binary)
	if err != nil {
		return err
	}
	defer f.Close()
	if info, err := f.Stat(); err == nil {
		fmt.Fprintf(os.Stderr, "Uploading the panel (%.1f MB, compressed on the way)...\n", float64(info.Size())/(1<<20))
	}

	pr, pw := io.Pipe()
	go func() {
		gz := gzip.NewWriter(pw)
		_, err := io.Copy(gz, f)
		if err == nil {
			err = gz.Close()
		}
		pw.CloseWithError(err)
	}()
	cmd := s.ssh(ctx, s.destination, fmt.Sprintf("gunzip > '%[1]s/apanel' && chmod 700 '%[1]s/apanel'", s.remoteDir))
	cmd.Stdin = pr
	err = cmd.Run()
	// Unblocks the compressing goroutine if ssh stopped reading early
	pr.Close()
	if err != nil {
		return fmt.Errorf("upload failed: %w", err)
	}
	return nil
}

// runPanel runs the panel with the tunnel until the session ends and returns ssh's exit status.
func (s *session) runPanel(ctx context.Context, panelURL string) (int, error) {
	sudo := ""
	if s.sudo {
		sudo = "sudo "
	}
	command := fmt.Sprintf("cd '%[1]s' && %[2]s./apanel -session -socket '%[1]s/apanel.sock' -token-file '%[1]s/token' -remove-executable",
		s.remoteDir, sudo)

	// A terminal on the server lets sudo ask for its password and delivers Ctrl+C and hangups to the panel
	tty := "-T"
	if isTerminal(os.Stdin) {
		tty = "-t"
	}
	cmd := s.ssh(ctx, tty, "-o", "ExitOnForwardFailure=yes",
		"-L", fmt.Sprintf("127.0.0.1:%d:%s/apanel.sock", s.localPort, s.remoteDir), s.destination, command)
	cmd.Stdout = os.Stdout
	if tty == "-t" {
		cmd.Stdin = os.Stdin
	} else {
		// Without a terminal, the panel exits when its input ends. Our own input may be empty
		// (e.g. /dev/null), so the panel gets a pipe that stays open until this process exits.
		stdin, err := cmd.StdinPipe()
		if err != nil {
			return 0, err
		}
		defer stdin.Close()
	}

	fmt.Fprintf(os.Stderr, "Starting the panel on %s, press Ctrl+C to stop it\n", panelURL)
	err := cmd.Run()
	status := 0
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		status = exitErr.ExitCode()
	} else if err != nil {
		return 0, err
	}

	// The panel exits with 0 when the session is stopped
	switch {
	case ctx.Err() != nil:
		return 0, ctx.Err()
	case status == 0:
		fmt.Fprintln(os.Stderr, "Session ended, cleaning up")
	case status == sshExitConnectionLost:
		fmt.Fprintln(os.Stderr, "Connection lost, cleaning up")
	default:
		fmt.Fprintf(os.Stderr, "The panel stopped with status %d, cleaning up\n", status)
	}
	return status, nil
}

// openWhenReady opens the login link once the tunnel answers with HTTP.
// It may take a while with --sudo, the password is typed first.
func (s *session) openWhenReady(ctx context.Context, panelURL, loginURL string) {
	client := &http.Client{Timeout: 2 * time.Second}
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(500 * time.Millisecond):
		}
		resp, err := client.Get(panelURL)
		if err != nil {
			continue
		}
		resp.Body.Close()
		if !s.noBrowser {
			if err := exec.Command("xdg-open", loginURL).Run(); err == nil {
				return
			}
		}
		// ssh may have put the terminal in raw mode, where "\n" doesn't return the cursor
		fmt.Fprintf(os.Stderr, "\r\nOpen this link to log in (it works once): %s\r\n\r\n", loginURL)
		return
	}
}

// cleanup removes what the session created. The panel removes its own files, this catches
// what is left if it was killed. It runs after cancellation, so it doesn't use that context.
func (s *session) cleanup() {
	if s.work == "" {
		return
	}
	if _, err := os.Stat(s.control); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if s.remoteDir != "" {
			rm := s.ssh(ctx, s.destination, fmt.Sprintf("rm -rf '%s'", s.remoteDir))
			rm.Stderr = nil
			rm.Run()
		}
		exit := s.ssh(ctx, "-O", "exit", s.destination)
		exit.Stderr = nil
		exit.Run()
	}
	os.RemoveAll(s.work)
}

// goArch maps `uname -m` to a GOARCH the panel is built for.
func goArch(machine string) (string, error) {
	switch machine {
	case "x86_64":
		return "amd64", nil
	case "aarch64", "arm64":
		return "arm64", nil
	}
	return "", fmt.Errorf("unsupported server CPU: %s", machine)
}

var elfMachines = map[string]elf.Machine{
	"amd64": elf.EM_X86_64,
	"arm64": elf.EM_AARCH64,
}

// checkBinary makes sure the binary is a Linux executable for arch. Anything else would be
// run by the server's shell, or fail there with a confusing error.
func checkBinary(path, arch string) error {
	f, err := elf.Open(path)
	if err != nil {
		return fmt.Errorf("%s is not a Linux executable", path)
	}
	defer f.Close()
	if f.Type != elf.ET_EXEC && f.Type != elf.ET_DYN {
		return fmt.Errorf("%s is not an executable", path)
	}
	if f.Machine != elfMachines[arch] {
		built := f.Machine.String()
		for name, machine := range elfMachines {
			if machine == f.Machine {
				built = name
			}
		}
		return fmt.Errorf("%s is built for %s, the server needs %s (GOARCH=%s ./build.sh)", path, built, arch, arch)
	}
	return nil
}

// isDynamic reports whether the binary needs a dynamic loader, i.e. the libc of the machine it runs on.
func isDynamic(path string) (bool, error) {
	f, err := elf.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	for _, p := range f.Progs {
		if p.Type == elf.PT_INTERP {
			return true, nil
		}
	}
	return false, nil
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// freePort returns a local port nothing listens on.
func freePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

// isTerminal reports whether f is a terminal, like isatty: /dev/null is a character device too.
func isTerminal(f *os.File) bool {
	var termios syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), syscall.TCGETS, uintptr(unsafe.Pointer(&termios)))
	return errno == 0
}
