// Package models defines Temino's configuration and runtime data.
//
// The on-disk format is versioned and intentionally independent of the
// previous Tauri build: config.json holds a version envelope, ports are
// numbers, and launch settings are grouped under "launch".
package models

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// LaunchMode chooses how an app starts.
type LaunchMode string

const (
	// LaunchShell runs a script through a shell.
	LaunchShell LaunchMode = "shell"
	// LaunchCommand runs an executable with arguments, without a shell.
	LaunchCommand LaunchMode = "command"
)

// ShellKind names the shell used by LaunchShell.
type ShellKind string

const (
	ShellAuto       ShellKind = "auto"
	ShellCmd        ShellKind = "cmd"
	ShellPowerShell ShellKind = "powershell"
	ShellSh         ShellKind = "sh"
	ShellBash       ShellKind = "bash"
	ShellZsh        ShellKind = "zsh"
)

// Status is the lifecycle state of one managed app.
type Status string

const (
	StatusStopped  Status = "stopped"
	StatusStarting Status = "starting"
	StatusRunning  Status = "running"
	StatusStopping Status = "stopping"
	StatusExited   Status = "exited"
	StatusFailed   Status = "failed"
	StatusExternal Status = "external"
)

// Running reports whether the app occupies the session.
func (s Status) Running() bool {
	return s == StatusStarting || s == StatusRunning || s == StatusStopping
}

// Stream names where a log line came from.
type Stream string

const (
	StreamStdout Stream = "stdout"
	StreamStderr Stream = "stderr"
	StreamSystem Stream = "system"
)

// LaunchConfig describes how to start an app.
type LaunchConfig struct {
	Mode       LaunchMode `json:"mode"`
	Shell      ShellKind  `json:"shell,omitempty"`
	Script     string     `json:"script,omitempty"`
	Executable string     `json:"executable,omitempty"`
	Args       []string   `json:"args,omitempty"`
}

// WebConfig is the address the managed app should serve.
type WebConfig struct {
	Host string `json:"host,omitempty"`
	Port int    `json:"port,omitempty"`
}

// AppConfig is one managed application.
type AppConfig struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Launch     LaunchConfig      `json:"launch"`
	WorkingDir string            `json:"workingDir,omitempty"`
	Env        map[string]string `json:"env,omitempty"`
	Web        WebConfig         `json:"web"`
	Files      []string          `json:"files,omitempty"`
	Logging    bool              `json:"logging"`
	CreatedAt  time.Time         `json:"createdAt"`
	UpdatedAt  time.Time         `json:"updatedAt"`
}

// ProcessState is the current runtime state of one app.
type ProcessState struct {
	ID        string     `json:"id"`
	Status    Status     `json:"status"`
	PID       int        `json:"pid,omitempty"`
	StartedAt *time.Time `json:"startedAt,omitempty"`
	ExitCode  *int       `json:"exitCode,omitempty"`
	Error     string     `json:"error,omitempty"`
}

// LogEntry is one line of output kept in memory.
type LogEntry struct {
	Sequence    uint64    `json:"sequence"`
	Timestamp   time.Time `json:"timestamp"`
	Stream      Stream    `json:"stream"`
	Text        string    `json:"text"`
	ReplaceLast bool      `json:"replaceLast"`
}

// RuntimeEntry records a process this app started, for recovery.
type RuntimeEntry struct {
	AppID       string    `json:"appId"`
	PID         int       `json:"pid"`
	CommandHash string    `json:"commandHash"`
	StartedAt   time.Time `json:"startedAt"`
}

// KillPortResult reports what killing the processes on a port did.
type KillPortResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	PIDs    []int  `json:"pids"`
}

// Clone returns a deep copy safe to edit without touching the original.
func (a AppConfig) Clone() AppConfig {
	out := a
	if a.Env != nil {
		out.Env = make(map[string]string, len(a.Env))
		for key, value := range a.Env {
			out.Env[key] = value
		}
	}
	out.Launch.Args = append([]string(nil), a.Launch.Args...)
	out.Files = append([]string(nil), a.Files...)
	return out
}

// NewID returns a random UUID v4.
func NewID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand failing is unrecoverable for practical purposes; fall
		// back to a time based value so the app still works.
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	var out [36]byte
	hex.Encode(out[0:8], b[0:4])
	out[8] = '-'
	hex.Encode(out[9:13], b[4:6])
	out[13] = '-'
	hex.Encode(out[14:18], b[6:8])
	out[18] = '-'
	hex.Encode(out[19:23], b[8:10])
	out[23] = '-'
	hex.Encode(out[24:36], b[10:16])
	return string(out[:])
}

// Normalize fills defaults shared by loading and validation.
func (a *AppConfig) Normalize() {
	a.Name = strings.TrimSpace(a.Name)
	a.WorkingDir = strings.TrimSpace(a.WorkingDir)
	a.Launch.Script = strings.TrimSpace(a.Launch.Script)
	a.Launch.Executable = strings.TrimSpace(a.Launch.Executable)
	a.Web.Host = strings.TrimSpace(a.Web.Host)
	if a.Launch.Mode == "" {
		a.Launch.Mode = LaunchShell
	}
	if a.Launch.Mode == LaunchShell && a.Launch.Shell == "" {
		a.Launch.Shell = ShellAuto
	}
	if a.Web.Host == "" {
		a.Web.Host = "localhost"
	}
	if a.Env == nil {
		a.Env = map[string]string{}
	}
	if a.Files == nil {
		a.Files = []string{}
	}
	if a.Launch.Args == nil {
		a.Launch.Args = []string{}
	}
	if a.ID == "" {
		a.ID = NewID()
	}
	if a.CreatedAt.IsZero() {
		a.CreatedAt = time.Now().UTC()
	}
	a.UpdatedAt = time.Now().UTC()
}

// Validate reports problems that keep the app from starting or saving.
func (a *AppConfig) Validate() error {
	if strings.TrimSpace(a.ID) == "" {
		return errors.New("应用 ID 不能为空")
	}
	if strings.TrimSpace(a.Name) == "" {
		return errors.New("应用名称不能为空")
	}
	switch a.Launch.Mode {
	case LaunchShell:
		if strings.TrimSpace(a.Launch.Script) == "" {
			return errors.New("启动脚本不能为空")
		}
		switch a.Launch.Shell {
		case ShellAuto, ShellCmd, ShellPowerShell, ShellSh, ShellBash, ShellZsh:
		default:
			return fmt.Errorf("未知的 Shell: %s", a.Launch.Shell)
		}
	case LaunchCommand:
		if strings.TrimSpace(a.Launch.Executable) == "" {
			return errors.New("可执行程序不能为空")
		}
	default:
		return fmt.Errorf("未知的启动模式: %s", a.Launch.Mode)
	}
	if a.Web.Port < 0 || a.Web.Port > 65535 {
		return errors.New("端口必须是 1 到 65535 之间的整数")
	}
	for key := range a.Env {
		if strings.TrimSpace(key) == "" {
			return errors.New("环境变量名不能为空")
		}
		if strings.ContainsAny(key, "=\x00") {
			return fmt.Errorf("环境变量名不能包含等号：%s", key)
		}
	}
	return nil
}

// URL returns the local address of the managed app, with a host a browser
// can reach (0.0.0.0 and :: become localhost, IPv6 is bracketed).
func (a AppConfig) URL() string {
	if a.Web.Port == 0 {
		return ""
	}
	host := strings.TrimSpace(a.Web.Host)
	if host == "" || host == "0.0.0.0" || host == "::" || host == "[::]" {
		host = "localhost"
	}
	host = strings.Trim(host, "[]")
	return "http://" + net.JoinHostPort(host, strconv.Itoa(a.Web.Port))
}

// CommandLine is what the app runs, for showing in the UI.
func (a AppConfig) CommandLine() string {
	if a.Launch.Mode == LaunchCommand {
		return strings.TrimSpace(a.Launch.Executable + " " + strings.Join(a.Launch.Args, " "))
	}
	return a.Launch.Script
}

// WebAddress is the address shown in the UI, without a scheme.
func (a AppConfig) WebAddress() string {
	if a.Web.Port == 0 {
		return ""
	}
	host := strings.TrimSpace(a.Web.Host)
	if host == "" || host == "0.0.0.0" || host == "::" || host == "[::]" {
		host = "localhost"
	}
	return net.JoinHostPort(host, strconv.Itoa(a.Web.Port))
}
