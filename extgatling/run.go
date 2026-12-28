/*
 * Copyright 2023 steadybit GmbH. All rights reserved.
 */

package extgatling

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	"github.com/steadybit/extension-gatling/config"
	extension_kit "github.com/steadybit/extension-kit"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extcmd"
	"github.com/steadybit/extension-kit/extconversion"
	"github.com/steadybit/extension-kit/extfile"
	"github.com/steadybit/extension-kit/extmask"
	"github.com/steadybit/extension-kit/extutil"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
)

type GatlingLoadTestRunAction struct{}

type GatlingLoadTestRunState struct {
	Command     []string  `json:"command"`
	Pid         int       `json:"pid"`
	CmdStateID  string    `json:"cmdStateId"`
	ExecutionId uuid.UUID `json:"executionId"`
}

// Make sure action implements all required interfaces
var (
	_ action_kit_sdk.Action[GatlingLoadTestRunState]           = (*GatlingLoadTestRunAction)(nil)
	_ action_kit_sdk.ActionWithStatus[GatlingLoadTestRunState] = (*GatlingLoadTestRunAction)(nil)
	_ action_kit_sdk.ActionWithStop[GatlingLoadTestRunState]   = (*GatlingLoadTestRunAction)(nil)
)

func NewGatlingLoadTestRunAction() action_kit_sdk.Action[GatlingLoadTestRunState] {
	return &GatlingLoadTestRunAction{}
}

func (l *GatlingLoadTestRunAction) NewEmptyState() GatlingLoadTestRunState {
	return GatlingLoadTestRunState{}
}

func (l *GatlingLoadTestRunAction) Describe() action_kit_api.ActionDescription {
	description := action_kit_api.ActionDescription{
		Id:          actionId,
		Label:       "Gatling",
		Description: "Execute a Gatling load test.",
		Version:     extbuild.GetSemverVersionStringOrUnknown(),
		Icon:        new(actionIcon),
		Technology:  new("Gatling"),
		Kind:        action_kit_api.LoadTest,
		TimeControl: action_kit_api.TimeControlInternal,
		Hint: &action_kit_api.ActionHint{
			Content: "Load tests run in the Gatling extension that takes part in the experiment and use the resources of the system it is installed on.",
			Type:    action_kit_api.HintWarning,
		},
		Parameters: []action_kit_api.ActionParameter{
			{
				Name:        "file",
				Label:       "Gatling sources",
				Description: new("Upload your Gatling sources. ZIP files will be extracted."),
				Type:        action_kit_api.ActionParameterTypeFile,
				Required:    new(true),
				AcceptedFileTypes: new([]string{
					".zip",
					".java",
					".scala",
					".kt",
				}),
			},
			{
				Name:        "parameter",
				Label:       "Parameter",
				Description: new("Parameters will be accessible from your Gatling source via Java system properties, e.g. System.getProperty(\"myParameter\")."),
				Type:        action_kit_api.ActionParameterTypeKeyValue,
				Required:    new(false),
			},
			{
				Name:        "simulation",
				Label:       "Simulation",
				Description: new("Class name of the simulation to execute. Can be omitted if there is only one simulation in the source files."),
				Type:        action_kit_api.ActionParameterTypeString,
				Required:    new(false),
			},
		},
		Status: new(action_kit_api.MutatingEndpointReferenceWithCallInterval{
			CallInterval: new("5s"),
		}),
		Stop: new(action_kit_api.MutatingEndpointReference{}),
	}

	if config.Config.EnableLocationSelection {
		description.Parameters = append(description.Parameters, action_kit_api.ActionParameter{
			Name:  "-",
			Label: "Filter Gatling locations",
			Type:  action_kit_api.ActionParameterTypeTargetSelection,
			Order: new(3),
		})
		description.TargetSelection = new(action_kit_api.TargetSelection{
			TargetType: targetType,
			DefaultBlastRadius: new(action_kit_api.DefaultBlastRadius{
				Mode:  action_kit_api.DefaultBlastRadiusModeMaximum,
				Value: 1,
			}),
			MissingQuerySelection: extutil.Ptr(action_kit_api.MissingQuerySelectionIncludeAll),
		})
	}

	return description
}

type GatlingLoadTestRunConfig struct {
	Parameter  []map[string]string
	File       string
	Simulation string
}

func (l *GatlingLoadTestRunAction) Prepare(_ context.Context, state *GatlingLoadTestRunState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	var config GatlingLoadTestRunConfig
	if err := extconversion.Convert(request.Config, &config); err != nil {
		return nil, extension_kit.ToError("Failed to unmarshal the config", err)
	}
	executionRoot := fmt.Sprintf("/tmp/steadybit/%v", request.ExecutionId) //Folder is managed by action_kit_sdk's file download handling
	if err := exec.Command("cp", "-r", "gatling-maven-scaffold", executionRoot).Run(); err != nil {
		return nil, extension_kit.ToError("Failed to copy Gatling scaffold", err)
	}
	srcFolder := fmt.Sprintf("%v/gatling-maven-scaffold/src/test/code", executionRoot)
	if err := os.Mkdir(srcFolder, 0755); err != nil {
		return nil, extension_kit.ToError("Failed to create src folder", err)
	}

	var messages []action_kit_api.Message
	if filepath.Ext(config.File) == ".zip" {
		log.Info().Msgf("Extracting %s to %s", config.File, srcFolder)
		skipped, err := unzip(config.File, srcFolder)
		if err != nil {
			return nil, extension_kit.ToError("Failed to unzip file", err)
		}
		if len(skipped) > 0 {
			messages = append(messages, action_kit_api.Message{
				Level:   extutil.Ptr(action_kit_api.Warn),
				Message: fmt.Sprintf("Not extracted from %s, neither a file nor a folder: %s", filepath.Base(config.File), strings.Join(skipped, ", ")),
			})
		}
	} else {
		if err := exec.Command("mv", config.File, srcFolder).Run(); err != nil {
			return nil, extension_kit.ToError("Failed to move file", err)
		}
	}
	oldSrcFolder := srcFolder
	if HasFileWithSuffix(srcFolder, "scala") {
		log.Info().Msg("Detected Scala files, using Scala")
		srcFolder = fmt.Sprintf("%v/gatling-maven-scaffold/src/test/scala", executionRoot)
	} else if HasFileWithSuffix(srcFolder, "kt") {
		log.Info().Msg("Detected Kotlin files, using Kotlin")
		srcFolder = fmt.Sprintf("%v/gatling-maven-scaffold/src/test/kotlin", executionRoot)
	} else if HasFileWithSuffix(srcFolder, "java") {
		log.Info().Msg("Detected Java files, using Java")
		srcFolder = fmt.Sprintf("%v/gatling-maven-scaffold/src/test/java", executionRoot)
	} else {
		return nil, extension_kit.ExtensionError{Title: "No source files found"}
	}
	err := os.Rename(oldSrcFolder, srcFolder)
	if err != nil {
		return nil, extension_kit.ToError("Failed to prepare source folder", err)
	}

	//available parameters: mvn gatling:help -Ddetail=true -Dgoal=test

	command := []string{
		"mvn",
		"integration-test",
		"-o", // offline
		fmt.Sprintf("-Dgatling.runDescription=\"%s\"", runDescription(request.ExecutionContext)),
	}
	if config.Simulation != "" {
		command = append(command, "-Dgatling.simulationClass="+config.Simulation)
	}
	if config.Parameter != nil {
		for _, value := range config.Parameter {
			command = append(command, fmt.Sprintf("-D%v=%v ", value["key"], value["value"]))
		}
	}
	if strings.HasSuffix(srcFolder, "kotlin") {
		command = append(command, "-Pkotlin")
	} else if strings.HasSuffix(srcFolder, "scala") {
		command = append(command, "-Pscala")
	}

	state.ExecutionId = request.ExecutionId
	state.Command = command

	if len(messages) == 0 {
		return nil, nil
	}
	return &action_kit_api.PrepareResult{Messages: extutil.Ptr(messages)}, nil
}

func HasFileWithSuffix(root, suffix string) bool {
	found := false
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			log.Warn().Err(err).Msg("Error walking the path searching for gatling simulations.")
			return nil
		}
		if !info.IsDir() && strings.HasSuffix(info.Name(), suffix) {
			found = true
			return filepath.SkipAll
		}
		return nil
	})

	if err != nil {
		log.Warn().Err(err).Msg("Error walking the path searching for gatling simulations.")
	}
	return found
}

// secretArgs are the user's system properties (-Dkey=value), which may carry secrets. The properties the extension sets
// itself stay readable.
var secretArgs = extmask.Args{
	Prefixes: []string{"-D"},
	Keep:     []string{"gatling.runDescription", "gatling.simulationClass"},
}

// secretValues returns the values of the user's system properties whose name looks secret, to hide them in Gatling's
// output. Other properties are load settings ("users=1000"); hiding them would garble the stats. Prepare appends a
// space to each value, which the output doesn't show.
func secretValues(command []string) []string {
	// trim the space Prepare appends before the values are read: with it, a URL without a path doesn't parse and its
	// password would not be found
	trimmed := make([]string, len(command))
	for i, arg := range command {
		trimmed[i] = strings.TrimSpace(arg)
	}
	return secretArgs.SecretValues(trimmed)
}

func (l *GatlingLoadTestRunAction) Start(_ context.Context, state *GatlingLoadTestRunState) (*action_kit_api.StartResult, error) {
	log.Info().Msgf("Starting Gatling load test with command: %s", secretArgs.Join(state.Command))
	executionRoot := fmt.Sprintf("/tmp/steadybit/%v", state.ExecutionId) //Folder is managed by action_kit_sdk's file download handling
	cmd := exec.Command(state.Command[0], state.Command[1:]...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Dir = fmt.Sprintf("%v/gatling-maven-scaffold", executionRoot)
	cmdState := extcmd.NewCmdState(cmd)
	// simulations may print the properties they get, so secret values must not show in the execution log
	cmdState.MaskValues(secretValues(state.Command)...)
	state.CmdStateID = cmdState.Id
	err := cmd.Start()
	if err != nil {
		return nil, extension_kit.ToError("Failed to start command", err)
	}

	state.Pid = cmd.Process.Pid
	go func() {
		if cmdErr := cmdState.Wait(); cmdErr != nil {
			log.Error().Msgf("Failed to execute gatling: %s", cmdErr)
		}
	}()
	log.Info().Msgf("Started load test.")

	state.Command = nil
	return nil, nil
}

func (l *GatlingLoadTestRunAction) Status(_ context.Context, state *GatlingLoadTestRunState) (*action_kit_api.StatusResult, error) {
	log.Debug().Msgf("Checking Gatling status for %d\n", state.Pid)

	cmdState, err := extcmd.GetCmdState(state.CmdStateID)
	if err != nil {
		return nil, extension_kit.ToError("Failed to find command state", err)
	}

	var result action_kit_api.StatusResult

	// check if gatling is still running
	exitCode := cmdState.ExitCode()
	stdOut := cmdState.GetLines(false)
	stdOutToLog(stdOut)
	if exitCode == -1 {
		log.Debug().Msgf("Gatling is still running")
		result.Completed = false
	} else if exitCode == 0 {
		log.Info().Msgf("Gatling run completed successfully")
		result.Completed = true
	} else if exitCode == 2 {
		result.Completed = true
		result.Error = &action_kit_api.ActionKitError{
			Status: extutil.Ptr(action_kit_api.Failed),
			Title:  "Gatling run ended with failing assertions",
			Detail: extutil.Ptr("Reports are attached."),
		}
	} else {
		result.Completed = true
		result.Error = &action_kit_api.ActionKitError{
			Status: extutil.Ptr(action_kit_api.Errored),
			Title:  fmt.Sprintf("Gatling run failed with exit code %d", exitCode),
		}
	}

	messages := stdOutToMessages(stdOut)
	log.Debug().Msgf("Returning %d messages", len(messages))

	result.Messages = new(messages)
	return &result, nil
}

func (l *GatlingLoadTestRunAction) Stop(_ context.Context, state *GatlingLoadTestRunState) (*action_kit_api.StopResult, error) {
	if state.CmdStateID == "" {
		log.Info().Msg("Gatling not yet started, nothing to stop.")
		return nil, nil
	}

	cmdState, err := extcmd.GetCmdState(state.CmdStateID)
	if err != nil {
		return nil, extension_kit.ToError("Failed to find command state", err)
	}
	extcmd.RemoveCmdState(state.CmdStateID)

	// kill Gatling if it is still running
	gracefulKill(state.Pid, cmdState)

	// read Stout and Stderr and send it as Messages
	stdOut := cmdState.GetLines(true)
	stdOutToLog(stdOut)
	messages := stdOutToMessages(stdOut)

	// read return code and send it as Message
	exitCode := cmdState.ExitCode()
	var resultErr *action_kit_api.ActionKitError
	if exitCode > 0 {
		messages = append(messages, action_kit_api.Message{
			Level:   extutil.Ptr(action_kit_api.Error),
			Message: fmt.Sprintf("Gatling run stopped with exit code %d", exitCode),
		})
		if exitCode == 2 {
			resultErr = &action_kit_api.ActionKitError{
				Status: extutil.Ptr(action_kit_api.Failed),
				Title:  "Gatling run ended with failing assertions",
				Detail: extutil.Ptr("Reports are attached."),
			}
		} else if exitCode != 130 { //130 is "killed by SIGINT" which is expected when you cancel a run
			resultErr = &action_kit_api.ActionKitError{
				Status: extutil.Ptr(action_kit_api.Errored),
				Title:  fmt.Sprintf("Gatling run failed with exit code %d", exitCode),
			}
		}
	}

	artifacts := make([]action_kit_api.Artifact, 0)
	executionRoot := fmt.Sprintf("/tmp/steadybit/%v", state.ExecutionId) //Folder is managed by action_kit_sdk's file download handling
	reports, err := findReportFolders(executionRoot)
	if err != nil {
		return nil, extension_kit.ToError("Failed to look for Gatling reports", err)
	}
	if len(reports) == 0 {
		messages = append(messages, action_kit_api.Message{
			Level:   extutil.Ptr(action_kit_api.Warn),
			Message: fmt.Sprintf("Found no Gatling report below %s, so none is attached to this run.", executionRoot),
		})
	}

	for _, report := range reports {
		name := filepath.Base(report)
		// Keep the zip outside the folder being zipped.
		zippedReport := filepath.Join(executionRoot, name+".zip")
		log.Info().Msgf("Zipping report %s to %s", report, zippedReport)
		if err := zipDir(report, zippedReport); err != nil {
			return nil, extension_kit.ToError("Failed to zip report", err)
		}
		content, err := extfile.File2Base64(zippedReport)
		if err != nil {
			return nil, err
		}
		artifacts = append(artifacts, action_kit_api.Artifact{
			// Gatling names the report folder "<simulation>-<timestamp>";
			// including it keeps the artifacts of a run that produced
			// several reports apart -- they would otherwise all be
			// attached under the same label.
			Label: fmt.Sprintf("$(experimentKey)_$(executionId)_%s_report.zip", name),
			Data:  content,
		})
	}

	log.Debug().Msgf("Returning %d messages", len(messages))
	return &action_kit_api.StopResult{
		Artifacts: new(artifacts),
		Messages:  new(messages),
		Error:     resultErr,
	}, nil
}

func gracefulKill(pid int, cmdState *extcmd.CmdState) {
	if cmdState.ExitCode() != -1 {
		return
	}

	log.Info().Msg("Gatling process running - send SIGINT.")
	_ = syscall.Kill(-pid, syscall.SIGINT)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("Gatling process still running - send SIGKILL.")
			_ = syscall.Kill(-pid, syscall.SIGKILL)
			return
		case <-time.After(1000 * time.Millisecond):
			if cmdState.ExitCode() != -1 {
				log.Info().Msg("Gatling process stopped (SIGINT).")
				return
			}
		}
	}
}

// findReportFolders returns every directory below root that holds a simulation.log.
//
// It searches rather than computing the path because the location is Gatling's to choose, not ours:
// the plugin declares resultsFolder as @Parameter(defaultValue = "${project.build.directory}/gatling",
// readonly = true), so it can be set neither by a -D property nor from the pom.
func findReportFolders(root string) ([]string, error) {
	var reports []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		if _, err := os.Stat(filepath.Join(path, "simulation.log")); err == nil {
			reports = append(reports, path)
			return fs.SkipDir
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(reports)
	return reports, nil
}

// runDescription labels the Gatling run with what the platform told us about the execution. A run without an
// experiment behind it (a standalone execution) has no experiment key, so every field is optional here.
func runDescription(ctx *action_kit_api.ExecutionContext) string {
	description := "executed by Steadybit"
	if ctx == nil {
		return description
	}
	if ctx.ExperimentKey != nil {
		description = fmt.Sprintf("%s - Experiment %s", description, *ctx.ExperimentKey)
	}
	if ctx.ExecutionId != nil {
		description = fmt.Sprintf("%s - Execution %d", description, *ctx.ExecutionId)
	}
	return description
}
