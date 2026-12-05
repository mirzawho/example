package server_test

import (
	"bytes"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mirzawho/example/internal/storage"
)

// TestCommandStartsServerAndReportsConfigurationErrors describes: Command starts server and reports configuration errors
//
// The compiled command serves configured paths and exits nonzero for invalid configuration and startup errors.
func TestCommandStartsServerAndReportsConfigurationErrors(t *testing.T) {
	binary := buildCommandBinary(t)
	dataPath := filepath.Join(t.TempDir(), "tasks.json")

	// Reserve and release a local port for the child process. Releasing it before
	// startup leaves a small bind race, but avoids relying on a fixed port.
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve local port: %v", err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatalf("release local port: %v", err)
	}

	child := exec.Command(binary, "-addr", address, "-data", dataPath)
	var stdout, stderr bytes.Buffer
	child.Stdout = &stdout
	child.Stderr = &stderr
	if err := child.Start(); err != nil {
		t.Fatalf("start command: %v", err)
	}
	done := make(chan struct{})
	var childErr error
	go func() {
		childErr = child.Wait()
		close(done)
	}()
	t.Cleanup(func() {
		select {
		case <-done:
		default:
			_ = child.Process.Kill()
			<-done
		}
	})

	baseURL := "http://" + address
	client := &http.Client{Timeout: 250 * time.Millisecond}
	deadline := time.Now().Add(5 * time.Second)
	var readyResponse *http.Response
	for readyResponse == nil {
		select {
		case <-done:
			t.Fatalf("command exited before becoming ready: %v\nstdout: %s\nstderr: %s", childErr, stdout.String(), stderr.String())
		default:
		}
		response, err := client.Get(baseURL + "/api/v1/tasks")
		if err == nil {
			readyResponse = response
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("command did not become ready: %v", err)
		}
		time.Sleep(25 * time.Millisecond)
	}
	if readyResponse.StatusCode != http.StatusNotImplemented {
		t.Errorf("GET /api/v1/tasks status = %d, want 501", readyResponse.StatusCode)
	}
	readyResponse.Body.Close()

	for _, route := range []struct {
		path string
		want int
	}{
		{path: "/mcp", want: http.StatusNotImplemented},
		{path: "/unknown", want: http.StatusNotFound},
	} {
		response, err := client.Get(baseURL + route.path)
		if err != nil {
			t.Fatalf("GET %s after readiness: %v", route.path, err)
		}
		if response.StatusCode != route.want {
			t.Errorf("GET %s status = %d, want %d", route.path, response.StatusCode, route.want)
		}
		response.Body.Close()
	}

	if _, err := os.Stat(dataPath); err != nil {
		t.Fatalf("data file after startup: %v", err)
	}
	store, err := storage.Open(dataPath)
	if err != nil {
		t.Fatalf("open initialized data file: %v", err)
	}
	snapshot, err := store.Read()
	if err != nil {
		t.Fatalf("read initialized data file: %v", err)
	}
	if snapshot.Tasks == nil || len(snapshot.Tasks) != 0 || snapshot.NextID != 1 {
		t.Errorf("initial data snapshot = %#v, want empty tasks and NextID 1", snapshot)
	}

	corruptPath := filepath.Join(t.TempDir(), "corrupt.json")
	corrupt := []byte(`{"tasks":[broken json`)
	if err := os.WriteFile(corruptPath, corrupt, 0o600); err != nil {
		t.Fatalf("write corrupt data file: %v", err)
	}
	for _, args := range [][]string{
		{"-addr", address, "-data", ""},
		{"-addr", "not-an-address", "-data", filepath.Join(t.TempDir(), "bad-address.json")},
		{"-addr", address, "-data", corruptPath},
	} {
		command := exec.Command(binary, args...)
		output, err := command.CombinedOutput()
		if err == nil {
			t.Errorf("command %q succeeded, want nonzero exit; output=%s", args, output)
		} else if strings.TrimSpace(string(output)) == "" {
			t.Errorf("command %q failed without diagnostic output", args)
		}
	}
	corruptAfter, err := os.ReadFile(corruptPath)
	if err != nil {
		t.Fatalf("read corrupt data file after failed startup: %v", err)
	}
	if !bytes.Equal(corruptAfter, corrupt) {
		t.Errorf("corrupt data file changed: before %q, after %q", corrupt, corruptAfter)
	}
}

func buildCommandBinary(t *testing.T) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "example")
	command := exec.Command("go", "build", "-o", binary, "../../cmd/example")
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("build command binary: %v\n%s", err, output)
	}
	if _, err := os.Stat(binary); err != nil {
		t.Fatalf("built command binary: %v", err)
	}
	return binary
}

// TestCommandExposesRESTAndPreservesTasksAcrossRestart describes: Command exposes REST and preserves tasks across restart
//
// The real command exposes the REST handler and persists changes across process restart while MCP remains unavailable.
func TestCommandExposesRESTAndPreservesTasksAcrossRestart(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
