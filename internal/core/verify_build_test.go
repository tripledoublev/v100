package core

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tripledoublev/v100/internal/core/executor"
	"github.com/tripledoublev/v100/internal/tools"
)

type recordingSession struct {
	calls  int
	result executor.Result
}

func TestShouldVerifyBuildAfterShellReadOnlyCommand(t *testing.T) {
	args, err := json.Marshal(map[string]string{"cmd": "seq 1 12000"})
	if err != nil {
		t.Fatal(err)
	}
	if shouldVerifyBuildAfterTool(tools.Sh(), args) {
		t.Fatal("read-only shell command should not trigger build verification")
	}
}

func TestShouldVerifyBuildAfterShellMutatingCommand(t *testing.T) {
	args, err := json.Marshal(map[string]string{"cmd": "printf hi > note.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if !shouldVerifyBuildAfterTool(tools.Sh(), args) {
		t.Fatal("mutating shell command should trigger build verification")
	}
}

func (s *recordingSession) ID() string                  { return "recording" }
func (s *recordingSession) Type() string                { return "host" }
func (s *recordingSession) Start(context.Context) error { return nil }
func (s *recordingSession) Close() error                { return nil }
func (s *recordingSession) Workspace() string           { return "" }
func (s *recordingSession) Run(_ context.Context, _ executor.RunRequest) (executor.Result, error) {
	s.calls++
	return s.result, nil
}

func TestVerifyBuildUsesActiveSession(t *testing.T) {
	runDir := t.TempDir()
	reg := tools.NewRegistry([]string{"sh"})
	reg.Register(tools.Sh())
	session := &recordingSession{}

	loop := &Loop{
		Run:     &Run{ID: "verify-build-test", Dir: runDir, TraceFile: filepath.Join(runDir, "trace.jsonl")},
		Tools:   reg,
		Session: session,
		Mapper:  NewPathMapper(runDir, runDir),
	}

	if err := loop.verifyBuild(context.Background(), "step-1"); err != nil {
		t.Fatalf("verifyBuild() error = %v", err)
	}
	if session.calls != 1 {
		t.Fatalf("session calls = %d, want 1", session.calls)
	}
	for _, msg := range loop.Messages {
		if msg.Role == "system" {
			t.Fatalf("unexpected system alert injected on successful build: %q", msg.Content)
		}
	}
}

func TestShouldVerifyBuildAfterShellRedirection(t *testing.T) {
	for _, tc := range []struct {
		cmd  string
		want bool
	}{
		{"git status 2>/dev/null", false},
		{"go test ./... 2>&1 | tail", false},
		{"git status >/dev/null 2>&1", false},
		{"printf hi > note.txt 2>/dev/null", true},
		{"printf hi >/dev/null.log", true},
		{"printf hi >/dev/null.log; git status >/dev/null", true},
	} {
		args, err := json.Marshal(map[string]string{"cmd": tc.cmd})
		if err != nil {
			t.Fatal(err)
		}
		if got := shouldVerifyBuildAfterTool(tools.Sh(), args); got != tc.want {
			t.Errorf("shouldVerifyBuildAfterTool(%q) = %t, want %t", tc.cmd, got, tc.want)
		}
	}
}

func TestVerifyBuildReportsFailureAgainAfterSuccess(t *testing.T) {
	runDir := t.TempDir()
	reg := tools.NewRegistry([]string{"sh"})
	reg.Register(tools.Sh())
	session := &recordingSession{}
	loop := &Loop{
		Run:     &Run{ID: "verify-build-test", Dir: runDir},
		Tools:   reg,
		Session: session,
	}
	failure := executor.Result{ExitCode: 1, Stderr: "package outside main module\nexample.go:1: syntax error"}
	for _, step := range []struct {
		result executor.Result
		alerts int
	}{
		{failure, 1},
		{failure, 1},
		{executor.Result{}, 1},
		{failure, 2},
	} {
		session.result = step.result
		if err := loop.verifyBuild(context.Background(), "step"); err != nil {
			t.Fatal(err)
		}
		if got := len(loop.Messages); got != step.alerts {
			t.Fatalf("got %d alerts, want %d", got, step.alerts)
		}
	}
	if !strings.Contains(loop.Messages[0].Content, "syntax error") {
		t.Fatalf("diagnostics missing from alert: %q", loop.Messages[0].Content)
	}
}
