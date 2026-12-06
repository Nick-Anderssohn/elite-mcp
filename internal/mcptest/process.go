package mcptest

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// HangTimeout bounds every wait on a child process: its first answer and
	// each later request. It is generous on purpose. A freshly built program
	// can be held by antivirus scanning, so start-up time is logged, never
	// asserted; only a hang fails.
	HangTimeout = 2 * time.Minute

	// DefaultExitTimeout is how long Stop waits, after closing the child's
	// stdin, for it to exit by itself before killing it.
	DefaultExitTimeout = 30 * time.Second

	// waitDelay bounds how long Wait keeps reading the child's stderr after
	// the child has exited.
	waitDelay = 10 * time.Second
)

// Program is a server program to start as a child process.
type Program struct {
	Path        string        // the executable
	Args        []string      // its arguments
	Env         []string      // "KEY=value" entries added to the test's own environment
	ExitTimeout time.Duration // zero means DefaultExitTimeout
	// Private keeps out of everything mcptest prints what can name this PC's
	// user. The child's stderr is never printed: a failure says it was
	// hidden instead, because a server's log can hold private values, such
	// as the path of the player's journal folder, which holds the Windows
	// account name. The program is named by its file name alone, and an
	// error of the system, which can hold its path, is left out. Stderr
	// still returns the stderr, for a test to search.
	Private bool
}

// hiddenStderr is what mcptest prints in place of a private child's stderr.
const hiddenStderr = "(hidden: the program's stderr can hold private values)"

// name is how mcptest names the program in what it prints: by its path, or
// by its file name alone when it is private.
func (prog Program) name() string {
	if prog.Private {
		return filepath.Base(prog.Path)
	}
	return prog.Path
}

// ReRun returns the Program that re-runs the current test binary as the
// server, the way the SDK's own tests do. The child gets envKey=1 in its
// environment; the test package's TestMain must check it and run the server
// instead of the tests.
func ReRun(t testing.TB, envKey string, args ...string) Program {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("mcptest: finding the test binary: %v", err)
	}
	return Program{Path: exe, Args: args, Env: []string{envKey + "=1"}}
}

// Built returns the Program for a built executable. A relative path is
// resolved against the module root, found by walking up from the working
// directory to go.mod. The file must exist.
func Built(t testing.TB, path string, args ...string) Program {
	t.Helper()
	if !filepath.IsAbs(path) {
		path = filepath.Join(moduleRoot(t), path)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("mcptest: the program to test: %v", err)
	}
	return Program{Path: path, Args: args}
}

func moduleRoot(t testing.TB) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("mcptest: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("mcptest: no go.mod above the working directory")
		}
		dir = parent
	}
}

// Process is a server running as a child process, with its stdin and stdout
// connected to the test over real pipes and its stderr captured.
//
// A process is stopped when the test ends, also when the test fails.
type Process struct {
	t       testing.TB
	prog    Program
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  *teeReader
	stderr  *lockedBuffer
	started time.Time

	mu     sync.Mutex
	conn   io.Closer // the one connection over stdio, once made
	exited bool      // Stop has run
	err    error     // Stop's result
}

// Start starts prog as a child process. It logs the program's path, or its
// file name when the program is private, so a test's output shows which
// program it ran.
func Start(t testing.TB, prog Program) *Process {
	t.Helper()
	cmd := exec.Command(prog.Path, prog.Args...)
	cmd.Env = append(os.Environ(), prog.Env...)
	cmd.WaitDelay = waitDelay
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("mcptest: %v", err)
	}
	// The test owns the read end of stdout, not exec: Wait would close an
	// exec pipe as soon as the child exits, losing output not yet read.
	pr, pw, err := os.Pipe()
	if err != nil {
		t.Fatalf("mcptest: %v", err)
	}
	cmd.Stdout = pw
	stderr := &lockedBuffer{}
	cmd.Stderr = stderr

	started := time.Now()
	if err := cmd.Start(); err != nil {
		_ = pr.Close()
		_ = pw.Close()
		if prog.Private {
			t.Fatalf("mcptest: %s could not be started", prog.name())
		}
		t.Fatalf("mcptest: starting %s: %v", prog.Path, err)
	}
	// The child has its own copy; this one would keep stdout open forever.
	_ = pw.Close()

	p := &Process{
		t:       t,
		prog:    prog,
		cmd:     cmd,
		stdin:   stdin,
		stdout:  &teeReader{r: pr},
		stderr:  stderr,
		started: started,
	}
	t.Logf("mcptest: started %s (pid %d)", prog.name(), cmd.Process.Pid)
	t.Cleanup(func() {
		p.mu.Lock()
		stoppedByTest := p.exited
		p.mu.Unlock()
		if err := p.Stop(); err != nil && !stoppedByTest {
			t.Errorf("mcptest: %v\nstderr:\n%s", err, p.printableStderr())
		}
	})
	return p
}

// Path is the program the process runs.
func (p *Process) Path() string { return p.prog.Path }

// Stderr is everything the child has written to stderr so far. A test whose
// program is private must not print it.
func (p *Process) Stderr() string { return p.stderr.String() }

// printableStderr is the child's stderr as mcptest prints it: hidden when
// the program is private.
func (p *Process) printableStderr() string {
	if p.prog.Private {
		return hiddenStderr
	}
	return p.Stderr()
}

// Stdout is everything read from the child's stdout so far. It is safe to
// call during a session, while the client is waiting for the child to write.
// It is complete once Stop has returned.
func (p *Process) Stdout() []byte { return p.stdout.copied() }

// StdoutMessages decodes Stdout as newline-delimited JSON-RPC messages. It
// returns an error naming the first line that is not one, so a test can
// show that nothing but MCP reached stdout. Call it after Stop.
func (p *Process) StdoutMessages() ([]jsonrpc.Message, error) {
	var msgs []jsonrpc.Message
	sc := bufio.NewScanner(bytes.NewReader(p.Stdout()))
	sc.Buffer(nil, mcp.DefaultMaxLineLength)
	for n := 1; sc.Scan(); n++ {
		line := bytes.TrimRight(sc.Bytes(), "\r")
		if len(line) == 0 {
			continue
		}
		msg, err := jsonrpc.DecodeMessage(line)
		if err != nil {
			return msgs, fmt.Errorf("stdout line %d is not a JSON-RPC message (%v): %q", n, err, line)
		}
		msgs = append(msgs, msg)
	}
	return msgs, sc.Err()
}

// transport is the client end of the child's stdio. Closing the connection
// it makes closes the child's stdin.
func (p *Process) transport() mcp.Transport {
	return &mcp.IOTransport{Reader: io.NopCloser(p.stdout), Writer: p.stdin}
}

// mustHaveNoConn fails the test if the process already has a connection:
// stdio carries only one.
func (p *Process) mustHaveNoConn() {
	p.t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.conn != nil {
		p.t.Fatalf("mcptest: the process already has a connection; stdio carries only one")
	}
}

func (p *Process) setConn(c io.Closer) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.conn = c
}

func (p *Process) logFirstAnswer() {
	p.t.Helper()
	p.t.Logf("mcptest: %s answered its first request %v after it started", filepath.Base(p.prog.Path), time.Since(p.started))
}

// Connect connects a client session to the process over its stdio on path
// p, and fails the test unless the session negotiated that path's revision.
// Closing the session closes the child's stdin.
func (p *Process) Connect(path Path) *mcp.ClientSession {
	p.t.Helper()
	p.mustHaveNoConn()
	ctx, cancel := context.WithTimeout(context.Background(), HangTimeout)
	defer cancel()
	cs, err := NewClient().Connect(ctx, p.transport(), path.SessionOptions())
	if err != nil {
		p.t.Fatalf("mcptest: connecting to %s on the %s path: %v\nstderr:\n%s", p.prog.name(), path.Name, err, p.printableStderr())
	}
	p.setConn(cs)
	p.logFirstAnswer()
	CheckProtocol(p.t, cs, path)
	return cs
}

// ConnectRaw opens a raw connection to the process over its stdio and
// completes the handshake for path p: server/discover on the newest path,
// initialize and notifications/initialized on the older one. It fails the
// test unless the server answered with that path's revision.
func (p *Process) ConnectRaw(path Path) *RawConn {
	p.t.Helper()
	p.mustHaveNoConn()
	ctx, cancel := context.WithTimeout(context.Background(), HangTimeout)
	defer cancel()
	conn, err := p.transport().Connect(ctx)
	if err != nil {
		p.t.Fatalf("mcptest: %v", err)
	}
	rc := &RawConn{conn: conn, path: path}
	p.setConn(rc)
	if err := rc.handshake(ctx); err != nil {
		p.t.Fatalf("mcptest: raw handshake with %s on the %s path: %v\nstderr:\n%s", p.prog.name(), path.Name, err, p.printableStderr())
	}
	p.logFirstAnswer()
	return rc
}

// Stop closes the child's stdin (by closing its connection, if it has one)
// and waits for it to exit. It returns nil only if the child exited by
// itself with status 0 within the program's exit timeout; a child that did
// not is killed. Stop is safe to call more than once and returns the same
// result each time.
func (p *Process) Stop() error {
	p.t.Helper()
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.exited {
		p.err = p.stopLocked()
		p.exited = true
	}
	return p.err
}

// stopLocked does the work of Stop. p.mu is held.
func (p *Process) stopLocked() error {
	p.t.Helper()
	if p.conn != nil {
		_ = p.conn.Close()
	}
	_ = p.stdin.Close()

	limit := p.prog.ExitTimeout
	if limit <= 0 {
		limit = DefaultExitTimeout
	}
	closed := time.Now()
	killer := time.AfterFunc(limit, func() { _ = p.cmd.Process.Kill() })
	waitErr := p.cmd.Wait()
	killed := !killer.Stop()
	took := time.Since(closed)

	// The child has exited, so its stdout reaches end of file once what it
	// wrote has been read. Read the rest so Stdout is complete.
	p.stdout.drain()

	switch {
	case killed:
		return fmt.Errorf("%s did not exit within %v of its stdin closing, so it was killed", p.prog.name(), limit)
	case waitErr != nil:
		return fmt.Errorf("%s did not exit cleanly after its stdin closed: %w", p.prog.name(), waitErr)
	}
	p.t.Logf("mcptest: %s exited %v after its stdin closed", filepath.Base(p.prog.Path), took)
	return nil
}

// RawConn is a JSON-RPC connection to a child process with no MCP client on
// it, so a test can send requests the SDK's client would refuse to send,
// such as an unknown method.
type RawConn struct {
	conn mcp.Connection
	path Path

	mu   sync.Mutex
	next int
}

// Call sends a request and returns the response to it, skipping any other
// message that arrives first. On the newest path it adds the _meta entries
// that revision requires on every request; without them the server answers
// with an invalid-params error before it looks at the method. A response that
// carries an error is returned with a nil error; the error return is for a
// failure to send or receive.
func (c *RawConn) Call(ctx context.Context, method string, params map[string]any) (*jsonrpc.Response, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.next++
	id, err := jsonrpc.MakeID(fmt.Sprintf("mcptest-%d", c.next))
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(c.withMeta(params))
	if err != nil {
		return nil, err
	}
	if err := c.conn.Write(ctx, &jsonrpc.Request{ID: id, Method: method, Params: raw}); err != nil {
		return nil, fmt.Errorf("sending %s: %w", method, err)
	}
	for {
		msg, err := c.conn.Read(ctx)
		if err != nil {
			return nil, fmt.Errorf("waiting for the answer to %s: %w", method, err)
		}
		if resp, ok := msg.(*jsonrpc.Response); ok && resp.ID == id {
			return resp, nil
		}
	}
}

// Notify sends a notification. No _meta is added: the protocol defines it
// for requests only.
func (c *RawConn) Notify(ctx context.Context, method string, params map[string]any) error {
	raw, err := json.Marshal(params)
	if err != nil {
		return err
	}
	return c.conn.Write(ctx, &jsonrpc.Request{Method: method, Params: raw})
}

// Close closes the connection, which closes the child's stdin.
func (c *RawConn) Close() error { return c.conn.Close() }

// withMeta returns params, plus on the newest path the per-request _meta
// entries the client's own requests carry.
func (c *RawConn) withMeta(params map[string]any) map[string]any {
	out := maps.Clone(params)
	if out == nil {
		out = map[string]any{}
	}
	if c.path.ProtocolVersion != NewestProtocolVersion {
		return out
	}
	meta := map[string]any{}
	if m, ok := out["_meta"].(map[string]any); ok {
		maps.Copy(meta, m)
	}
	meta[mcp.MetaKeyProtocolVersion] = c.path.ProtocolVersion
	meta[mcp.MetaKeyClientInfo] = clientInfo
	meta[mcp.MetaKeyClientCapabilities] = map[string]any{}
	out["_meta"] = meta
	return out
}

func (c *RawConn) handshake(ctx context.Context) error {
	if c.path.ProtocolVersion == NewestProtocolVersion {
		resp, err := c.Call(ctx, "server/discover", nil)
		if err != nil {
			return err
		}
		var res mcp.DiscoverResult
		if err := DecodeResult(resp, &res); err != nil {
			return fmt.Errorf("server/discover: %w", err)
		}
		for _, v := range res.SupportedVersions {
			if v == c.path.ProtocolVersion {
				return nil
			}
		}
		return fmt.Errorf("server/discover: the server supports %v, not %s", res.SupportedVersions, c.path.ProtocolVersion)
	}

	resp, err := c.Call(ctx, "initialize", map[string]any{
		"protocolVersion": c.path.ProtocolVersion,
		"capabilities":    map[string]any{},
		"clientInfo":      clientInfo,
	})
	if err != nil {
		return err
	}
	var res mcp.InitializeResult
	if err := DecodeResult(resp, &res); err != nil {
		return fmt.Errorf("initialize: %w", err)
	}
	if res.ProtocolVersion != c.path.ProtocolVersion {
		return fmt.Errorf("initialize: negotiated %q, want %q", res.ProtocolVersion, c.path.ProtocolVersion)
	}
	return c.Notify(ctx, "notifications/initialized", nil)
}

// DecodeResult decodes the result of a successful response into v. It
// returns an error if the response carries an error instead.
func DecodeResult(resp *jsonrpc.Response, v any) error {
	if resp.Error != nil {
		return fmt.Errorf("error reply: %w", resp.Error)
	}
	return json.Unmarshal(resp.Result, v)
}

// ErrorCode returns the JSON-RPC error code of a response, and false if the
// response carries no error or one without a code.
func ErrorCode(resp *jsonrpc.Response) (int64, bool) {
	var we *jsonrpc.Error
	if resp == nil || !errors.As(resp.Error, &we) {
		return 0, false
	}
	return we.Code, true
}

// teeReader reads the child's stdout and keeps a copy of every byte read.
//
// Two locks. readMu covers each read and its copy, so the copy keeps the
// order of the stream even when the SDK's reader and drain take turns; it is
// held while a read waits on the pipe, which for an idle child is until the
// child next writes. bufMu covers only the copy, so copied never waits on a
// blocked read. Lock order: readMu, then bufMu.
type teeReader struct {
	readMu sync.Mutex
	r      *os.File
	done   bool

	bufMu sync.Mutex
	buf   bytes.Buffer
}

func (t *teeReader) Read(b []byte) (int, error) {
	t.readMu.Lock()
	defer t.readMu.Unlock()
	if t.done {
		return 0, io.EOF
	}
	n, err := t.r.Read(b)
	t.bufMu.Lock()
	t.buf.Write(b[:n])
	t.bufMu.Unlock()
	return n, err
}

// drain reads to end of file and closes the pipe. Call it only once the
// child has exited.
func (t *teeReader) drain() {
	var chunk [4096]byte
	for {
		if _, err := t.Read(chunk[:]); err != nil {
			break
		}
	}
	t.readMu.Lock()
	defer t.readMu.Unlock()
	t.done = true
	_ = t.r.Close()
}

// copied returns the bytes read so far. It never waits on a read in progress.
func (t *teeReader) copied() []byte {
	t.bufMu.Lock()
	defer t.bufMu.Unlock()
	return bytes.Clone(t.buf.Bytes())
}

// lockedBuffer is a bytes.Buffer safe for exec's stderr copier and a test to
// use at once.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
