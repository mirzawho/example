package integration_test

import "testing"

// TestRESTAndMCPSharePersistedTaskLifecycle describes: REST and MCP share persisted task lifecycle
//
// A real executable exposes both interfaces and preserves bidirectional task changes and soft deletion after process restart.
func TestRESTAndMCPSharePersistedTaskLifecycle(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}

// TestRESTAndMCPConcurrentOperationsRemainConsistent describes: REST and MCP concurrent operations remain consistent
//
// Concurrent REST and MCP operations against a race-instrumented executable retain all committed tasks and return consistent lists.
func TestRESTAndMCPConcurrentOperationsRemainConsistent(t *testing.T) {
	// TODO: Implement test.
	t.Fatal("test not implemented")
}
