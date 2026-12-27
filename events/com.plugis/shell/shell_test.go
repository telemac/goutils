package shell

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/cloudevents/sdk-go/v2/event"
	"github.com/sirupsen/logrus"
	"github.com/telemac/goutils/natsevents"
)

func TestCommandTimeout(t *testing.T) {
	for _, test := range []struct {
		value any
		want  time.Duration
	}{
		{nil, 5 * time.Minute},
		{int32(30), 30 * time.Second},
		{"10", 10 * time.Second},
		{int32(301), 5 * time.Minute},
		{int32(300), 5 * time.Minute},
	} {
		request := event.New()
		if test.value != nil {
			request.SetExtension("timeout", test.value)
		}
		got, err := commandTimeout(&request)
		if err != nil || got != test.want {
			t.Errorf("timeout %v: got (%v, %v), want (%v, nil)", test.value, got, err, test.want)
		}
	}
}

func TestCommandTimeoutRejectsInvalidValues(t *testing.T) {
	for _, value := range []any{int32(0), int32(-1), "invalid"} {
		request := event.New()
		request.SetExtension("timeout", value)
		if _, err := commandTimeout(&request); err == nil {
			t.Errorf("expected an error for timeout %v", value)
		}
	}
}

// Run the test binary as a portable command, without a shell or a NATS server.
func TestShellCommandHelper(t *testing.T) {
	switch os.Getenv("GOUTILS_SHELL_TEST") {
	case "slow":
		time.Sleep(5 * time.Second)
	case "fail":
		os.Exit(2)
	case "success":
		fmt.Print("done")
		os.Exit(0)
	}
}

func runTestCommand(t *testing.T, mode string, timeout any) (*event.Event, error) {
	t.Helper()
	t.Setenv("GOUTILS_SHELL_TEST", mode)
	svc := &ShellService{}
	svc.SetLogger(logrus.NewEntry(logrus.New()))
	request := natsevents.NewEvent("", "com.plugis.shell.command", ShellCommandParams{
		Command: []string{os.Args[0], "-test.run=^TestShellCommandHelper$"},
	})
	if timeout != nil {
		request.SetExtension("timeout", timeout)
	}
	response, err := svc.eventHandler("test", request, nil, nil)
	if response == nil || response.Extensions()["responsefor"] != request.ID() {
		t.Fatalf("missing response for command: %v", err)
	}
	return response, err
}

func TestShellCommandDeadline(t *testing.T) {
	_, err := runTestCommand(t, "slow", int32(1))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}
}

func TestShellCommandOutput(t *testing.T) {
	response, err := runTestCommand(t, "success", nil)
	if err != nil {
		t.Fatal(err)
	}
	var result ShellCommandParams
	if err := response.DataAs(&result); err != nil {
		t.Fatal(err)
	}
	if result.Response != "done" {
		t.Errorf("unexpected output %q", result.Response)
	}
}

func TestShellCommandExitError(t *testing.T) {
	_, err := runTestCommand(t, "fail", "10")
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 2 {
		t.Errorf("expected exit code 2, got %v", err)
	}
}
