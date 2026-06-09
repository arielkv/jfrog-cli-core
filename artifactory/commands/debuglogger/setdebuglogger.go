package debuglogger

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"

	"github.com/jfrog/gofrog/version"
	"github.com/jfrog/jfrog-cli-core/v2/artifactory/utils"
	"github.com/jfrog/jfrog-cli-core/v2/utils/config"
	"github.com/jfrog/jfrog-client-go/utils/errorutils"
	"github.com/jfrog/jfrog-client-go/utils/log"
)

// setDebugLoggersRequest matches the POST body for /artifactory/api/system/debug/loggers.
type setDebugLoggersRequest struct {
	// Classes maps logger name → level string (e.g. "debug", "trace").
	Classes map[string]string `json:"classes"`
	// Timer is the number of seconds to keep the debug level active before auto-reset.
	Timer int `json:"timer"`
}

// SetDebugLoggerCommand implements the "rt debug-logger set" command.
type SetDebugLoggerCommand struct {
	serverDetails *config.ServerDetails
	presetNames   []string
	timer         int  // 0 means "use the smart default"
	level         string
	force         bool
}

func NewSetDebugLoggerCommand() *SetDebugLoggerCommand {
	return &SetDebugLoggerCommand{}
}

func (c *SetDebugLoggerCommand) SetServerDetails(serverDetails *config.ServerDetails) *SetDebugLoggerCommand {
	c.serverDetails = serverDetails
	return c
}

func (c *SetDebugLoggerCommand) SetPresetNames(presets []string) *SetDebugLoggerCommand {
	c.presetNames = presets
	return c
}

func (c *SetDebugLoggerCommand) SetTimer(timer int) *SetDebugLoggerCommand {
	c.timer = timer
	return c
}

func (c *SetDebugLoggerCommand) SetLevel(level string) *SetDebugLoggerCommand {
	c.level = level
	return c
}

func (c *SetDebugLoggerCommand) SetForce(force bool) *SetDebugLoggerCommand {
	c.force = force
	return c
}

func (c *SetDebugLoggerCommand) CommandName() string {
	return "rt_debug_logger_set"
}

func (c *SetDebugLoggerCommand) ServerDetails() (*config.ServerDetails, error) {
	return c.serverDetails, nil
}

func (c *SetDebugLoggerCommand) Run() error {
	if err := c.validatePresets(); err != nil {
		return err
	}

	classes, hasVerbose, err := c.buildClassesMap()
	if err != nil {
		return err
	}

	if hasVerbose && !c.force {
		return fmt.Errorf(
			"one or more selected presets are marked verbose and may severely impact performance.\n"+
				"Re-run with --force to proceed. Consider using a short --timer (e.g. 300).\n"+
				"Verbose presets selected: %s",
			c.verbosePresetNames(),
		)
	}
	if hasVerbose {
		log.Warn("⚠  Verbose preset(s) enabled: " + c.verbosePresetNames() +
			". These can heavily impact Artifactory performance. Remove them promptly after capturing logs.")
	}

	timer := c.resolveTimer(hasVerbose)

	servicesManager, err := utils.CreateServiceManager(c.serverDetails, -1, 0, false)
	if err != nil {
		return err
	}

	serviceDetails := servicesManager.GetConfig().GetServiceDetails()

	// Verify minimum Artifactory version (7.77.0).
	artVersion, err := servicesManager.GetVersion()
	if err != nil {
		return fmt.Errorf("failed to retrieve Artifactory version: %w", err)
	}
	if !version.NewVersion(artVersion).AtLeast(minArtifactoryVersion) {
		return fmt.Errorf("the debug-logger API requires Artifactory %s or later (found %s)", minArtifactoryVersion, artVersion)
	}

	requestBody, err := json.Marshal(setDebugLoggersRequest{Classes: classes, Timer: timer})
	if err != nil {
		return errorutils.CheckError(err)
	}

	httpDetails := serviceDetails.CreateHttpClientDetails()
	httpDetails.SetContentTypeApplicationJson()

	resp, body, err := servicesManager.Client().SendPost(
		serviceDetails.GetUrl()+debugLoggersAPI,
		requestBody,
		&httpDetails,
	)
	if err != nil {
		return err
	}
	if err = errorutils.CheckResponseStatusWithBody(resp, body, http.StatusOK); err != nil {
		return err
	}

	log.Info(fmt.Sprintf("Debug loggers set successfully for %d logger(s) — active for %d seconds.", len(classes), timer))
	log.Info("Loggers set:")
	loggerNames := make([]string, 0, len(classes))
	for name := range classes {
		loggerNames = append(loggerNames, name)
	}
	sort.Strings(loggerNames)
	for _, name := range loggerNames {
		log.Info(fmt.Sprintf("  %-80s [%s]", name, classes[name]))
	}
	log.Info(fmt.Sprintf("\nTo reset before the timer expires, run: jf rt debug-logger reset"))
	return nil
}

// validatePresets checks that every preset name provided by the user exists in the catalog.
func (c *SetDebugLoggerCommand) validatePresets() error {
	var unknown []string
	for _, name := range c.presetNames {
		if _, ok := Presets[name]; !ok {
			unknown = append(unknown, name)
		}
	}
	if len(unknown) > 0 {
		return fmt.Errorf("unknown preset(s): %s\nRun 'jf rt debug-logger list' to see all available presets", strings.Join(unknown, ", "))
	}
	if len(c.presetNames) == 0 {
		return fmt.Errorf("at least one --preset is required\nRun 'jf rt debug-logger list' to see all available presets")
	}
	return nil
}

// buildClassesMap merges loggers from all selected presets into a single map.
// When two presets define the same logger at different levels and no --level override
// is given, the higher verbosity level wins (trace > debug > info).
func (c *SetDebugLoggerCommand) buildClassesMap() (classes map[string]string, hasVerbose bool, err error) {
	classes = make(map[string]string)
	for _, name := range c.presetNames {
		preset := Presets[name]
		if preset.Verbose {
			hasVerbose = true
		}
		for _, entry := range preset.Loggers {
			level := entry.Level
			if c.level != "" {
				level = c.level
			}
			if existing, ok := classes[entry.Name]; ok && c.level == "" {
				classes[entry.Name] = higherLevel(existing, level)
			} else {
				classes[entry.Name] = level
			}
		}
	}
	if len(classes) > 100 {
		err = fmt.Errorf("the combined preset selection results in %d loggers, which exceeds the API maximum of 100", len(classes))
	}
	return
}

// resolveTimer determines the timer value to use, applying smart defaults when the
// caller did not explicitly supply one.
func (c *SetDebugLoggerCommand) resolveTimer(hasVerbose bool) int {
	if c.timer > 0 {
		return c.timer
	}
	if hasVerbose {
		return VerboseDefaultTimerSeconds
	}
	return DefaultTimerSeconds
}

// verbosePresetNames returns a comma-separated list of verbose preset IDs that are
// currently selected.
func (c *SetDebugLoggerCommand) verbosePresetNames() string {
	var names []string
	for _, name := range c.presetNames {
		if Presets[name].Verbose {
			names = append(names, name)
		}
	}
	return strings.Join(names, ", ")
}

// higherLevel returns whichever of a or b represents the more verbose log level.
func higherLevel(a, b string) string {
	rank := map[string]int{"error": 0, "warn": 1, "info": 2, "debug": 3, "trace": 4}
	if rank[strings.ToLower(b)] > rank[strings.ToLower(a)] {
		return b
	}
	return a
}
