package panel

import (
	"encoding/json"
	"errors"
	"os"
	"runtime"
	"syscall"
	"time"

	"github.com/mhsanaei/3x-ui/v3/internal/config"
	"github.com/mhsanaei/3x-ui/v3/internal/logger"
	"github.com/mhsanaei/3x-ui/v3/internal/web/global"
)

var errSealedUpdateDisabled = errors.New("sealed v3.12.0 release: panel self-update is disabled")

// PanelService provides business logic for panel management operations.
// It handles panel restart and the sealed-release update status surface.
type PanelService struct{}

// PanelUpdateInfo contains the current panel version. A sealed release never
// reports an upstream or newer version because self-update is disabled.
type PanelUpdateInfo struct {
	Channel         string `json:"channel"`
	CurrentVersion  string `json:"currentVersion"`
	LatestVersion   string `json:"latestVersion"`
	CurrentCommit   string `json:"currentCommit,omitempty"`
	LatestCommit    string `json:"latestCommit,omitempty"`
	UpdateAvailable bool   `json:"updateAvailable"`
}

const (
	updateStatePending = "pending"
	updateStateSuccess = "success"
	updateStateFailed  = "failed"
)

// PanelUpdateStatus reports the outcome of the most recently launched panel
// self-update. A sealed build has no updater, so this remains a best-effort
// read of any legacy status file left behind by an older installation.
type PanelUpdateStatus struct {
	RunID      string `json:"runId" example:"1735689600123456789"`
	State      string `json:"state" example:"success"`
	ExitCode   int    `json:"exitCode" example:"0"`
	FinishedAt int64  `json:"finishedAt" example:"1735689612"`
}

func (s *PanelService) RestartPanel(delay time.Duration) error {
	go func() {
		time.Sleep(delay)
		if global.TriggerRestart() {
			return
		}
		if runtime.GOOS == "windows" {
			logger.Error("panel restart: no restart hook registered (SIGHUP unsupported on Windows)")
			return
		}
		p, err := os.FindProcess(os.Getpid())
		if err != nil {
			logger.Error("panel restart: FindProcess failed:", err)
			return
		}
		if err := p.Signal(syscall.SIGHUP); err != nil {
			logger.Error("failed to send SIGHUP signal:", err)
		}
	}()
	return nil
}

// GetUpdateInfo returns the sealed release version without contacting GitHub.
// It never reports an available update and keeps the response compatible with
// the existing panel update API contract.
func (s *PanelService) GetUpdateInfo() (*PanelUpdateInfo, error) {
	current := config.GetBaseVersion()
	return &PanelUpdateInfo{
		Channel:         "sealed",
		CurrentVersion:  current,
		LatestVersion:   current,
		UpdateAvailable: false,
	}, nil
}

// StartUpdate intentionally rejects self-update on this sealed release.
func (s *PanelService) StartUpdate() (int64, error) {
	return 0, errSealedUpdateDisabled
}

// StartUpdateChannel intentionally rejects self-update on this sealed release.
func (s *PanelService) StartUpdateChannel(dev bool) (int64, error) {
	return 0, errSealedUpdateDisabled
}

// GetUpdateStatus reports the outcome of the most recently launched panel
// self-update, when a legacy status file exists. A sealed build does not
// create a new update run.
func (s *PanelService) GetUpdateStatus() *PanelUpdateStatus {
	data, err := os.ReadFile(config.GetUpdateStatusFilePath())
	if err != nil {
		return &PanelUpdateStatus{State: updateStatePending}
	}
	var status PanelUpdateStatus
	if err := json.Unmarshal(data, &status); err != nil {
		return &PanelUpdateStatus{State: updateStatePending}
	}
	if status.State != updateStateSuccess && status.State != updateStateFailed {
		status.State = updateStatePending
	}
	return &status
}
