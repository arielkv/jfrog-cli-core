package debuglogger

import (
	"fmt"
	"net/http"

	"github.com/jfrog/jfrog-cli-core/v2/artifactory/utils"
	"github.com/jfrog/jfrog-cli-core/v2/utils/config"
	"github.com/jfrog/jfrog-client-go/utils/errorutils"
	"github.com/jfrog/jfrog-client-go/utils/log"
)

// ResetDebugLoggerCommand implements "rt debug-logger reset".
// It sends DELETE to /artifactory/api/system/debug/loggers, which immediately restores
// all logger levels to their pre-set values without waiting for the timer to expire.
type ResetDebugLoggerCommand struct {
	serverDetails *config.ServerDetails
}

func NewResetDebugLoggerCommand() *ResetDebugLoggerCommand {
	return &ResetDebugLoggerCommand{}
}

func (c *ResetDebugLoggerCommand) SetServerDetails(serverDetails *config.ServerDetails) *ResetDebugLoggerCommand {
	c.serverDetails = serverDetails
	return c
}

func (c *ResetDebugLoggerCommand) CommandName() string {
	return "rt_debug_logger_reset"
}

func (c *ResetDebugLoggerCommand) ServerDetails() (*config.ServerDetails, error) {
	return c.serverDetails, nil
}

func (c *ResetDebugLoggerCommand) Run() error {
	servicesManager, err := utils.CreateServiceManager(c.serverDetails, -1, 0, false)
	if err != nil {
		return err
	}

	serviceDetails := servicesManager.GetConfig().GetServiceDetails()
	httpDetails := serviceDetails.CreateHttpClientDetails()

	resp, body, err := servicesManager.Client().SendDelete(
		serviceDetails.GetUrl()+debugLoggersAPI,
		nil,
		&httpDetails,
	)
	if err != nil {
		return err
	}
	if err = errorutils.CheckResponseStatusWithBody(resp, body, http.StatusOK); err != nil {
		// The API may return 200 "Logger levels were reset" or 404 if nothing was set.
		// Accept 404 gracefully — it means no active debug config exists.
		if resp != nil && resp.StatusCode == http.StatusNotFound {
			log.Info("No active debug logger configuration found — nothing to reset.")
			return nil
		}
		return fmt.Errorf("reset failed: %w", err)
	}

	log.Info("Debug logger levels have been reset to their default values.")
	return nil
}
