package proc

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"temino/internal/models"
	"temino/internal/store"
)

// stopGrace is how long a process tree gets to exit after the polite signal.
const stopGrace = 3 * time.Second

type activeProcess struct {
	pid     int
	tree    *processTree
	logging atomic.Bool
	logPath string
	fileMu  sync.Mutex
	file    *os.File
	readers sync.WaitGroup
}

func (a *activeProcess) write(entry models.LogEntry) {
	a.fileMu.Lock()
	defer a.fileMu.Unlock()
	if a.file == nil {
		if err := os.MkdirAll(filepath.Dir(a.logPath), 0o755); err != nil {
			return
		}
		file, err := os.OpenFile(a.logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			return
		}
		a.file = file
	}
	_, _ = fmt.Fprintf(a.file, "%s [%s] %s\n", entry.Timestamp.Format(time.RFC3339), entry.Stream, entry.Text)
}

func (a *activeProcess) close() {
	a.fileMu.Lock()
	defer a.fileMu.Unlock()
	if a.file != nil {
		_ = a.file.Close()
		a.file = nil
	}
}

// Manager starts and stops the configured apps and keeps their output.
//
// All methods are safe for concurrent use. State changes are announced
// through the callback set with SetOnChange; the UI coalesces them.
type Manager struct {
	mu      sync.Mutex
	states  map[string]models.ProcessState
	active  map[string]*activeProcess
	logs    map[string]*ringBuffer
	seq     atomic.Uint64
	logsDir string
	runtime *store.RuntimeStore
	onDirty func()
}

// New creates a manager that writes logs under logsDir.
func New(logsDir string, runtime *store.RuntimeStore) *Manager {
	return &Manager{
		states:  map[string]models.ProcessState{},
		active:  map[string]*activeProcess{},
		logs:    map[string]*ringBuffer{},
		logsDir: logsDir,
		runtime: runtime,
	}
}

// SetOnChange registers a callback run after any state or output change. It
// must not block; the UI uses it to mark itself dirty.
func (m *Manager) SetOnChange(fn func()) {
	m.mu.Lock()
	m.onDirty = fn
	m.mu.Unlock()
}

func (m *Manager) notify() {
	m.mu.Lock()
	fn := m.onDirty
	m.mu.Unlock()
	if fn != nil {
		fn()
	}
}

// State returns the state of one app, stopped when it never ran.
func (m *Manager) State(id string) models.ProcessState {
	m.mu.Lock()
	defer m.mu.Unlock()
	if state, ok := m.states[id]; ok {
		return state
	}
	return models.ProcessState{ID: id, Status: models.StatusStopped}
}

// States returns the states of the given apps.
func (m *Manager) States(apps []models.AppConfig) map[string]models.ProcessState {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string]models.ProcessState, len(apps))
	for _, app := range apps {
		if state, ok := m.states[app.ID]; ok {
			out[app.ID] = state
		} else {
			out[app.ID] = models.ProcessState{ID: app.ID, Status: models.StatusStopped}
		}
	}
	return out
}

// Running reports whether the app is managed by this session.
func (m *Manager) Running(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, ok := m.active[id]
	return ok
}

// Logs returns the output kept for an app.
func (m *Manager) Logs(id string) []models.LogEntry {
	m.mu.Lock()
	defer m.mu.Unlock()
	if ring, ok := m.logs[id]; ok {
		return ring.snapshot()
	}
	return nil
}

// LogsSince returns the output with a sequence greater than after.
func (m *Manager) LogsSince(id string, after uint64) []models.LogEntry {
	m.mu.Lock()
	defer m.mu.Unlock()
	if ring, ok := m.logs[id]; ok {
		return ring.since(after)
	}
	return nil
}

// Start launches an app and begins reading its output.
func (m *Manager) Start(app models.AppConfig) (models.ProcessState, error) {
	app.Normalize()
	if err := app.Validate(); err != nil {
		return m.State(app.ID), err
	}

	m.mu.Lock()
	if _, ok := m.active[app.ID]; ok {
		m.mu.Unlock()
		return m.State(app.ID), fmt.Errorf("%s 已在运行", app.Name)
	}
	if state, ok := m.states[app.ID]; ok && state.Status == models.StatusExternal {
		m.mu.Unlock()
		return state, fmt.Errorf("%s 的端口正被外部进程占用", app.Name)
	}
	m.mu.Unlock()

	cmd, err := buildCommand(app)
	if err != nil {
		m.failStart(app.ID, err.Error())
		return m.State(app.ID), err
	}

	cwd := app.WorkingDir
	if cwd == "" {
		cwd, err = os.Getwd()
		if err != nil {
			m.failStart(app.ID, err.Error())
			return m.State(app.ID), err
		}
	}
	info, err := os.Stat(cwd)
	if err != nil {
		err = fmt.Errorf("工作目录不存在: %s", cwd)
		m.failStart(app.ID, err.Error())
		return m.State(app.ID), err
	}
	if !info.IsDir() {
		err = fmt.Errorf("工作目录不是文件夹: %s", cwd)
		m.failStart(app.ID, err.Error())
		return m.State(app.ID), err
	}

	cmd.Dir = cwd
	cmd.Env = buildEnv(app)
	cmd.Stdin = nil
	configureCommand(cmd)

	stdout, err := newPipe()
	if err != nil {
		m.failStart(app.ID, err.Error())
		return m.State(app.ID), err
	}
	stderr, err := newPipe()
	if err != nil {
		stdout.closeAll()
		m.failStart(app.ID, err.Error())
		return m.State(app.ID), err
	}
	cmd.Stdout = stdout.w
	cmd.Stderr = stderr.w

	startedAt := time.Now()
	m.setState(models.ProcessState{
		ID:        app.ID,
		Status:    models.StatusStarting,
		StartedAt: &startedAt,
	})

	if err := cmd.Start(); err != nil {
		stdout.closeAll()
		stderr.closeAll()
		err = fmt.Errorf("启动失败: %w", err)
		m.failStart(app.ID, err.Error())
		return m.State(app.ID), err
	}
	stdout.w.Close()
	stderr.w.Close()

	tree, err := attachTree(cmd.Process.Pid)
	if err != nil {
		_ = cmd.Process.Kill()
		stdout.closeAll()
		stderr.closeAll()
		m.failStart(app.ID, err.Error())
		return m.State(app.ID), err
	}

	ap := &activeProcess{
		pid:     cmd.Process.Pid,
		tree:    tree,
		logPath: filepath.Join(m.logsDir, safeSegment(app.ID), startedAt.Format("20060102-150405.000")+".log"),
	}
	ap.logging.Store(app.Logging)

	m.mu.Lock()
	m.active[app.ID] = ap
	m.mu.Unlock()

	_ = m.runtime.Upsert(models.RuntimeEntry{
		AppID:       app.ID,
		PID:         ap.pid,
		CommandHash: commandHash(app),
		StartedAt:   startedAt,
	})

	running := models.ProcessState{
		ID:        app.ID,
		Status:    models.StatusRunning,
		PID:       ap.pid,
		StartedAt: &startedAt,
	}
	m.setState(running)

	ap.readers.Add(2)
	go m.readOutput(app.ID, stdout.r, models.StreamStdout, &ap.readers)
	go m.readOutput(app.ID, stderr.r, models.StreamStderr, &ap.readers)

	go m.wait(app.ID, cmd, ap, stdout.r, stderr.r)
	return running, nil
}

// Stop terminates an app's process tree.
func (m *Manager) Stop(id string) error {
	m.mu.Lock()
	state, hasState := m.states[id]
	if hasState && state.Status == models.StatusExternal {
		m.mu.Unlock()
		return errors.New("外部进程不能通过普通停止操作终止，请使用“Kill Port”")
	}
	ap, ok := m.active[id]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("应用 %s 未运行", id)
	}
	// Mark stopping under the same lock, so a process that exits right now
	// cannot have its Exited state overwritten afterwards.
	if hasState && (state.Status == models.StatusRunning || state.Status == models.StatusStarting) {
		state.Status = models.StatusStopping
		m.states[id] = state
	}
	m.mu.Unlock()
	m.notify()

	if err := ap.tree.terminate(stopGrace); err != nil {
		return fmt.Errorf("停止失败: %w", err)
	}
	return nil
}

// StopAll stops every app this session started.
func (m *Manager) StopAll() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.active))
	for id := range m.active {
		ids = append(ids, id)
	}
	m.mu.Unlock()
	var wg sync.WaitGroup
	for _, id := range ids {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			_ = m.Stop(id)
		}(id)
	}
	wg.Wait()
}

// StopAllWithin stops everything, giving up after d so quitting never hangs.
func (m *Manager) StopAllWithin(d time.Duration) {
	done := make(chan struct{})
	go func() {
		m.StopAll()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(d):
	}
}

// ClearLogs drops the output kept for an app.
func (m *Manager) ClearLogs(id string) models.ProcessState {
	m.mu.Lock()
	if ring, ok := m.logs[id]; ok {
		ring.clear()
	}
	state, ok := m.states[id]
	if !ok {
		state = models.ProcessState{ID: id, Status: models.StatusStopped}
		m.states[id] = state
	}
	m.mu.Unlock()
	m.notify()
	return state
}

// SetLogging turns saving an app's output on or off for the running process.
func (m *Manager) SetLogging(id string, enabled bool) {
	m.mu.Lock()
	ap := m.active[id]
	m.mu.Unlock()
	if ap != nil {
		ap.logging.Store(enabled)
	}
}

// ClearExternal forgets that an app's port was found occupied.
func (m *Manager) ClearExternal(id string) {
	m.mu.Lock()
	state, ok := m.states[id]
	if ok && state.Status == models.StatusExternal {
		state = models.ProcessState{ID: id, Status: models.StatusStopped}
		m.states[id] = state
	} else {
		ok = false
	}
	m.mu.Unlock()
	if ok {
		m.notify()
	}
}

// Forget removes all knowledge of an app, as deleting it does.
func (m *Manager) Forget(id string) {
	m.mu.Lock()
	delete(m.states, id)
	delete(m.logs, id)
	m.mu.Unlock()
	m.notify()
}

// RecoverExternal marks apps whose port is already in use as running outside
// this session, and clears runtime records of processes that are gone.
func (m *Manager) RecoverExternal(apps []models.AppConfig) {
	entries := map[string]models.RuntimeEntry{}
	for _, entry := range m.runtime.List() {
		entries[entry.AppID] = entry
	}
	for _, app := range apps {
		entry, hasEntry := entries[app.ID]
		if app.Web.Port == 0 {
			if hasEntry {
				_ = m.runtime.Remove(app.ID)
			}
			continue
		}
		if isPortOpen(app.Web.Host, app.Web.Port) {
			pid := 0
			var startedAt *time.Time
			if hasEntry && processAlive(entry.PID) {
				pid = entry.PID
				t := entry.StartedAt
				startedAt = &t
			}
			m.setState(models.ProcessState{
				ID:        app.ID,
				Status:    models.StatusExternal,
				PID:       pid,
				StartedAt: startedAt,
				Error:     "检测到端口已被当前 Temino 会话之外的进程占用，Temino 不会自动接管或终止该进程。",
			})
		} else if hasEntry {
			_ = m.runtime.Remove(app.ID)
		}
	}
}

// KillPort terminates whatever listens on a local port.
func (m *Manager) KillPort(port int) (models.KillPortResult, error) {
	pids, err := findPortPIDs(port)
	if err != nil {
		return models.KillPortResult{}, err
	}
	if len(pids) == 0 {
		return models.KillPortResult{
			Success: false,
			Message: fmt.Sprintf("没有进程在监听端口 %d", port),
			PIDs:    pids,
		}, nil
	}
	for _, pid := range pids {
		if err := killProcessTree(pid); err != nil {
			return models.KillPortResult{}, fmt.Errorf("无法结束进程 %d: %w", pid, err)
		}
	}
	return models.KillPortResult{
		Success: true,
		Message: fmt.Sprintf("已结束占用端口 %d 的进程", port),
		PIDs:    pids,
	}, nil
}

// IsPortOpen reports whether something accepts connections at host:port.
func (m *Manager) IsPortOpen(host string, port int) bool {
	return isPortOpen(host, port)
}

func (m *Manager) wait(id string, cmd *exec.Cmd, ap *activeProcess, stdout, stderr *os.File) {
	waitErr := cmd.Wait()

	drained := make(chan struct{})
	go func() {
		ap.readers.Wait()
		close(drained)
	}()
	select {
	case <-drained:
	case <-time.After(2 * time.Second):
		// A grandchild kept the pipe open. Closing the read end lets the
		// readers finish instead of leaving the app "running" forever.
		_ = stdout.Close()
		_ = stderr.Close()
		<-drained
	}
	_ = stdout.Close()
	_ = stderr.Close()

	code := -1
	if cmd.ProcessState != nil {
		code = cmd.ProcessState.ExitCode()
	}
	message := ""
	if waitErr != nil {
		var exitErr *exec.ExitError
		if !errors.As(waitErr, &exitErr) {
			message = waitErr.Error()
		}
	}
	m.finish(id, code, message)
}

func (m *Manager) readOutput(id string, reader io.Reader, stream models.Stream, wg *sync.WaitGroup) {
	defer wg.Done()
	decoder := &Decoder{}
	buf := make([]byte, 8192)
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			for _, line := range decoder.Push(buf[:n]) {
				m.pushLog(id, stream, line.Text, line.ReplaceLast)
			}
		}
		if err != nil {
			if line, ok := decoder.Finish(); ok {
				m.pushLog(id, stream, line.Text, line.ReplaceLast)
			}
			if !errors.Is(err, io.EOF) && !errors.Is(err, os.ErrClosed) {
				m.pushLog(id, models.StreamSystem, "读取输出失败: "+err.Error(), false)
			}
			return
		}
	}
}

func (m *Manager) pushLog(id string, stream models.Stream, text string, replaceLast bool) {
	entry := models.LogEntry{
		Sequence:    m.seq.Add(1),
		Timestamp:   time.Now().UTC(),
		Stream:      stream,
		Text:        text,
		ReplaceLast: replaceLast,
	}
	m.mu.Lock()
	ring, ok := m.logs[id]
	if !ok {
		ring = &ringBuffer{}
		m.logs[id] = ring
	}
	ring.append(entry, replaceLast)
	if ap := m.active[id]; ap != nil && ap.logging.Load() {
		ap.write(entry)
	}
	m.mu.Unlock()
	m.notify()
}

func (m *Manager) finish(id string, exitCode int, message string) {
	m.pushLog(id, models.StreamSystem, fmt.Sprintf("进程退出，代码: %d", exitCode), false)

	m.mu.Lock()
	if ap := m.active[id]; ap != nil {
		ap.close()
		ap.tree.close()
		delete(m.active, id)
	}
	state, ok := m.states[id]
	if !ok {
		state = models.ProcessState{ID: id}
	}
	m.mu.Unlock()

	_ = m.runtime.Remove(id)

	state.PID = 0
	code := exitCode
	state.ExitCode = &code
	state.Error = message
	if message != "" {
		state.Status = models.StatusFailed
	} else {
		state.Status = models.StatusExited
	}
	m.setState(state)
}

func (m *Manager) failStart(id, message string) {
	state := m.State(id)
	state.Status = models.StatusFailed
	state.PID = 0
	state.Error = message
	m.setState(state)
	m.pushLog(id, models.StreamSystem, message, false)
}

func (m *Manager) setState(state models.ProcessState) {
	m.mu.Lock()
	m.states[state.ID] = state
	m.mu.Unlock()
	m.notify()
}

type pipePair struct{ r, w *os.File }

func newPipe() (*pipePair, error) {
	reader, writer, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	return &pipePair{r: reader, w: writer}, nil
}

func (p *pipePair) closeAll() {
	if p.r != nil {
		_ = p.r.Close()
	}
	if p.w != nil {
		_ = p.w.Close()
	}
}

func isPortOpen(host string, port int) bool {
	if port <= 0 {
		return false
	}
	address := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", address, 350*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}

func buildEnv(app models.AppConfig) []string {
	values := map[string]string{}
	for _, item := range os.Environ() {
		if key, value, found := strings.Cut(item, "="); found {
			values[key] = value
		}
	}
	values["PATH"] = childPath()
	values["LANG"] = "en_US.UTF-8"
	values["PYTHONIOENCODING"] = "utf-8"
	values["PYTHONUTF8"] = "1"
	for key, value := range app.Env {
		values[key] = value
	}
	out := make([]string, 0, len(values))
	for key, value := range values {
		out = append(out, key+"="+value)
	}
	sort.Strings(out)
	return out
}

func commandHash(app models.AppConfig) string {
	payload, _ := json.Marshal(struct {
		Mode       models.LaunchMode `json:"mode"`
		Script     string            `json:"script"`
		Executable string            `json:"executable"`
		Args       []string          `json:"args"`
		Env        map[string]string `json:"env"`
		WorkingDir string            `json:"workingDir"`
	}{
		Mode:       app.Launch.Mode,
		Script:     app.Launch.Script,
		Executable: app.Launch.Executable,
		Args:       app.Launch.Args,
		Env:        app.Env,
		WorkingDir: app.WorkingDir,
	})
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func safeSegment(value string) string {
	var b strings.Builder
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}
