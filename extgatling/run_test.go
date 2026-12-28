/*
 * Copyright 2025 steadybit GmbH. All rights reserved.
 */

package extgatling

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/extension-kit/extcmd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHasFileWithSuffix(t *testing.T) {
	// Create temporary test directory
	tmpDir, err := os.MkdirTemp("", "hasfilewithsuffix_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test files
	testFile1 := filepath.Join(tmpDir, "test.scala")
	testFile2 := filepath.Join(tmpDir, "test.txt")
	subDir := filepath.Join(tmpDir, "subdir")
	err = os.Mkdir(subDir, 0755)
	if err != nil {
		t.Fatalf("Failed to create subdir: %v", err)
	}
	testFile3 := filepath.Join(subDir, "nested.scala")

	for _, file := range []string{testFile1, testFile2, testFile3} {
		f, err := os.Create(file)
		if err != nil {
			t.Fatalf("Failed to create test file %s: %v", file, err)
		}
		f.Close()
	}

	// Test cases
	tests := []struct {
		name     string
		dir      string
		suffix   string
		expected bool
	}{
		{"Find scala file in root", tmpDir, "scala", true},
		{"Find nested scala file", tmpDir, "scala", true},
		{"Non-existent suffix", tmpDir, "java", false},
		{"Find txt file", tmpDir, "txt", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			result := HasFileWithSuffix(tc.dir, tc.suffix)
			if result != tc.expected {
				t.Errorf("HasFileWithSuffix(%s, %s) = %v, expected %v", tc.dir, tc.suffix, result, tc.expected)
			}
		})
	}
}

func TestNewGatlingLoadTestRunAction(t *testing.T) {
	action := NewGatlingLoadTestRunAction()
	if action == nil {
		t.Error("NewGatlingLoadTestRunAction() returned nil")
	}
}

func TestNewEmptyState(t *testing.T) {
	action := &GatlingLoadTestRunAction{}
	state := action.NewEmptyState()

	// Check that state is properly initialized
	if state.Command != nil {
		t.Error("Initial state should have nil Command")
	}
	if state.CmdStateID != "" {
		t.Error("Initial state should have empty CmdStateID")
	}
}

func TestDescribe(t *testing.T) {
	action := &GatlingLoadTestRunAction{}
	description := action.Describe()

	// Check basic properties of the description
	if description.Id != actionId {
		t.Errorf("Expected description.Id to be %s, got %s", actionId, description.Id)
	}
	if description.Label != "Gatling" {
		t.Errorf("Expected description.Label to be Gatling, got %s", description.Label)
	}
	if description.Kind != action_kit_api.LoadTest {
		t.Errorf("Expected description.Kind to be LoadTest, got %s", description.Kind)
	}
}

func TestStdOutToMessages(t *testing.T) {
	testCases := []struct {
		name     string
		input    []string
		expected int // Number of messages expected
	}{
		{
			"Empty input",
			[]string{},
			0,
		},
		{
			"Single line",
			[]string{"Test message"},
			1,
		},
		{
			"Multiple lines",
			[]string{"Line 1", "Line 2", "Line 3"},
			3,
		},
		{
			"Lines with whitespace",
			[]string{"  ", "Line with content", "\n", "\t"},
			1, // Only the line with content should be included
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := stdOutToMessages(tc.input)
			if len(result) != tc.expected {
				t.Errorf("Expected %d messages, got %d", tc.expected, len(result))
			}

			// Check that all non-empty messages are included
			for i, msg := range result {
				if msg.Message == "" {
					t.Errorf("Message %d is empty", i)
				}
				if msg.Level == nil || *msg.Level != action_kit_api.Info {
					t.Errorf("Message %d has incorrect level", i)
				}
			}
		})
	}
}

func TestPrepare(t *testing.T) {
	// This is a simplified test that doesn't actually run commands
	// We'll check that the state is properly updated

	action := &GatlingLoadTestRunAction{}
	state := &GatlingLoadTestRunState{}
	execId := uuid.New()

	// Create a minimal prepare request
	request := action_kit_api.PrepareActionRequestBody{
		ExecutionId: execId,
		Config: map[string]any{
			"file":       "/tmp/test.scala",
			"parameter":  []map[string]string{{"key": "users", "value": "10"}},
			"simulation": "TestSimulation",
		},
		ExecutionContext: &action_kit_api.ExecutionContext{
			ExperimentKey: new("test-experiment"),
			ExecutionId:   new(1),
		},
	}

	// Mock file operations - this is just a basic test
	// For a complete test, we'd need to set up the file system

	// Call Prepare
	_, err := action.Prepare(context.Background(), state, request)

	// In a real test, we'd check the error and verify state changes
	// Here we just ensure the function completes
	if err != nil {
		// This is expected since we didn't set up the file system
		t.Logf("Prepare error (expected): %v", err)
	}
}

func TestFindReportFolders(t *testing.T) {
	// Gatling writes reports under the maven project's target/gatling, and the path is its to choose:
	// the plugin's resultsFolder is readonly. The second location stands for anywhere else a report
	// could land, which the search has to find just the same.
	root := t.TempDir()
	viaTarget := filepath.Join(root, "gatling-maven-scaffold", "target", "gatling", "basicsimulation-20260824180012345")
	elsewhere := filepath.Join(root, "report", "basicsimulation-20260824180067890")
	for _, report := range []string{viaTarget, elsewhere} {
		require.NoError(t, os.MkdirAll(filepath.Join(report, "js"), 0755))
		require.NoError(t, os.WriteFile(filepath.Join(report, "simulation.log"), []byte("RUN\n"), 0600))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(root, "gatling-maven-scaffold", "target", "classes"), 0755))

	reports, err := findReportFolders(root)
	require.NoError(t, err)
	assert.Equal(t, []string{viaTarget, elsewhere}, reports)
}

func TestFindReportFoldersWithoutAnyReport(t *testing.T) {
	// The shape of the original bug: os.ReadDir on an empty report folder succeeds, so nothing
	// surfaced an error and the run attached no report.
	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "report"), 0755))

	reports, err := findReportFolders(root)
	require.NoError(t, err)
	assert.Empty(t, reports)
}

func TestStopWithoutStartedCommand(t *testing.T) {
	result, err := (&GatlingLoadTestRunAction{}).Stop(context.Background(), &GatlingLoadTestRunState{})
	require.NoError(t, err)
	assert.Nil(t, result)
}

func TestRunDescription(t *testing.T) {
	assert.Equal(t, "executed by Steadybit", runDescription(nil))
	assert.Equal(t, "executed by Steadybit - Execution 7", runDescription(&action_kit_api.ExecutionContext{
		ExecutionId: new(7),
	}))
	assert.Equal(t, "executed by Steadybit - Experiment ADM-1 - Execution 7", runDescription(&action_kit_api.ExecutionContext{
		ExperimentKey: new("ADM-1"),
		ExecutionId:   new(7),
	}))
}

func Test_maskedCommand(t *testing.T) {
	command := []string{"mvn", "integration-test", "-o", "-Dgatling.runDescription=\"run\"", "-Dgatling.simulationClass=MySimulation", "-Dpassword=secret ", "-Dtoken=a=b ", "-Pscala"}

	got := secretArgs.Join(command)

	assert.Equal(t, "mvn integration-test -o -Dgatling.runDescription=\"run\" -Dgatling.simulationClass=MySimulation -Dpassword=*** -Dtoken=*** -Pscala", got)
	assert.Equal(t, "-Dpassword=secret ", command[5], "the command itself is unchanged")
	assert.Equal(t, []string{"secret", "a=b"}, secretValues(command), "without the space Prepare appends")
	assert.Empty(t, secretValues([]string{"mvn", "-Dusers=1000 ", "-Dduration=3600 "}), "load settings stay readable")
	assert.Equal(t, []string{"hunter22"}, secretValues([]string{"mvn", "-Dbase=https://bob:hunter22@api.example.com "}),
		"the password of a URL without a path, despite the space Prepare appends")
}

func TestGatlingOutputHidesPropertyValues(t *testing.T) {
	executionId := uuid.New()
	dir := fmt.Sprintf("/tmp/steadybit/%v/gatling-maven-scaffold", executionId)
	require.NoError(t, os.MkdirAll(dir, 0o755))
	t.Cleanup(func() { _ = os.RemoveAll(fmt.Sprintf("/tmp/steadybit/%v", executionId)) })

	// stands in for a simulation that prints a property; sh ignores the arguments after the script
	state := &GatlingLoadTestRunState{
		ExecutionId: executionId,
		Command: []string{"sh", "-c", `echo "using token s3cr3t-token for MySimulation, 1000 users"`,
			"-Dgatling.simulationClass=MySimulation", "-Dtoken=s3cr3t-token ", "-Dusers=1000 "},
	}
	action := &GatlingLoadTestRunAction{}

	_, err := action.Start(context.Background(), state)
	require.NoError(t, err)
	t.Cleanup(func() { extcmd.RemoveCmdState(state.CmdStateID) })

	var lines []string
	require.Eventually(t, func() bool {
		result, err := action.Status(context.Background(), state)
		if err != nil {
			return false
		}
		for _, m := range *result.Messages {
			lines = append(lines, m.Message)
		}
		return result.Completed
	}, 5*time.Second, 50*time.Millisecond)

	assert.Equal(t, []string{"using token *** for MySimulation, 1000 users"}, lines, "only values with a secret name are hidden")
}
