package panel

import (
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v3/internal/config"
)

func TestGetUpdateInfoReportsSealedNoUpdate(t *testing.T) {
	info, err := (&PanelService{}).GetUpdateInfo()
	if err != nil {
		t.Fatalf("GetUpdateInfo returned error: %v", err)
	}
	if info.Channel != "sealed" {
		t.Fatalf("Channel = %q, want %q", info.Channel, "sealed")
	}
	if info.UpdateAvailable {
		t.Fatal("UpdateAvailable = true, want false")
	}
	if info.CurrentVersion != config.GetBaseVersion() {
		t.Fatalf("CurrentVersion = %q, want %q", info.CurrentVersion, config.GetBaseVersion())
	}
	if info.LatestVersion != info.CurrentVersion {
		t.Fatalf("LatestVersion = %q, CurrentVersion = %q; sealed release must not report a newer version", info.LatestVersion, info.CurrentVersion)
	}
}

func TestStartUpdateRejectedOnSealedRelease(t *testing.T) {
	if _, err := (&PanelService{}).StartUpdate(); err == nil {
		t.Fatal("StartUpdate succeeded, want sealed-release error")
	}
	if _, err := (&PanelService{}).StartUpdateChannel(true); err == nil {
		t.Fatal("StartUpdateChannel(true) succeeded, want sealed-release error")
	}
	if _, err := (&PanelService{}).StartUpdateChannel(false); err == nil {
		t.Fatal("StartUpdateChannel(false) succeeded, want sealed-release error")
	}
}

func writeStatusFile(t *testing.T, path string, runID int64, state string) {
	t.Helper()
	body := fmt.Sprintf(`{"runId":"%d","state":"%s","exitCode":0,"finishedAt":%d}`, runID, state, time.Now().Unix())
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGetUpdateStatus(t *testing.T) {
	t.Setenv("XUI_DB_FOLDER", t.TempDir())
	path := config.GetUpdateStatusFilePath()
	svc := &PanelService{}

	if got := svc.GetUpdateStatus(); got.State != updateStatePending {
		t.Fatalf("missing status file: State = %q, want %q", got.State, updateStatePending)
	}

	writeStatusFile(t, path, 1735689600123456789, updateStateSuccess)
	got := svc.GetUpdateStatus()
	if got.RunID != "1735689600123456789" {
		t.Fatalf("RunID = %q, want %q", got.RunID, "1735689600123456789")
	}
	if got.State != updateStateSuccess {
		t.Fatalf("State = %q, want %q", got.State, updateStateSuccess)
	}

	if err := os.WriteFile(path, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := svc.GetUpdateStatus(); got.State != updateStatePending {
		t.Fatalf("corrupt status file: State = %q, want %q", got.State, updateStatePending)
	}

	writeStatusFile(t, path, 1, "some-unrecognized-state")
	if got := svc.GetUpdateStatus(); got.State != updateStatePending {
		t.Fatalf("unrecognized state normalizes to pending: State = %q, want %q", got.State, updateStatePending)
	}
}
