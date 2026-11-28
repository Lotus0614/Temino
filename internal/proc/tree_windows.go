//go:build windows

package proc

import (
	"fmt"
	"os/exec"
	"strconv"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// processTree is a process and its descendants, held in a Job Object so that
// Windows itself cleans them up if Temino exits or crashes.
type processTree struct {
	pid int
	job windows.Handle
}

func attachTree(pid int) (*processTree, error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("无法创建进程组: %w", err)
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{}
	info.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(
		job,
		windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		uint32(unsafe.Sizeof(info)),
	); err != nil {
		windows.CloseHandle(job)
		return nil, fmt.Errorf("无法配置进程组: %w", err)
	}
	process, err := windows.OpenProcess(
		windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(pid))
	if err != nil {
		windows.CloseHandle(job)
		return nil, fmt.Errorf("无法打开进程 %d: %w", pid, err)
	}
	defer windows.CloseHandle(process)
	if err := windows.AssignProcessToJobObject(job, process); err != nil {
		windows.CloseHandle(job)
		return nil, fmt.Errorf("无法把进程加入进程组: %w", err)
	}
	return &processTree{pid: pid, job: job}, nil
}

func (t *processTree) terminate(grace time.Duration) error {
	kill := exec.Command("taskkill", "/PID", strconv.Itoa(t.pid), "/T")
	kill.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = kill.Run()
	time.Sleep(grace)
	if err := windows.TerminateJobObject(t.job, 1); err != nil {
		if !processAlive(t.pid) {
			return nil
		}
		return err
	}
	return nil
}

func (t *processTree) close() {
	if t.job != 0 {
		_ = windows.CloseHandle(t.job)
		t.job = 0
	}
}

func configureCommand(cmd *exec.Cmd) {
	const (
		createNewProcessGroup = 0x0000_0200
		createNoWindow        = 0x0800_0000
	)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: createNewProcessGroup | createNoWindow,
		HideWindow:    true,
	}
}

// killProcessTree force-kills a process and its descendants, for Kill Port.
func killProcessTree(pid int) error {
	cmd := exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/T", "/F")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Run(); err != nil {
		if !processAlive(pid) {
			return nil
		}
		return err
	}
	return nil
}
