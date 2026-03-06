package configv3

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"code.dash.sh/cli/v9/util/trace"
)

// EnvOverride represents all the environment variables read by the CF CLI
type EnvOverride struct {
	BinaryName       string
	DASHColor          string
	DASHDialTimeout    string
	DASHHome           string
	DASHLogLevel       string
	DASHPassword       string
	DASHPluginHome     string
	DASHStagingTimeout string
	DASHStartupTimeout string
	DASHTrace          string
	DASHUsername       string
	DASHB3TraceID      string
	DockerPassword   string
	CNBCredentials   string
	Experimental     string
	ForceTTY         string
	HTTPSProxy       string
	Lang             string
	LCAll            string
}

// BinaryName returns the running name of the CF CLI
func (config *Config) BinaryName() string {
	return config.ENV.BinaryName
}

// CFPassword returns the value of the "DASH_PASSWORD" environment variable.
func (config *Config) DASHPassword() string {
	return config.ENV.DASHPassword
}

// CFUsername returns the value of the "DASH_USERNAME" environment variable.
func (config *Config) DASHUsername() string {
	return config.ENV.DASHUsername
}

// DialTimeout returns the timeout to use when dialing. This is based off of:
//  1. The $DASH_DIAL_TIMEOUT environment variable if set
//  2. Falling back to the default
func (config *Config) DialTimeout() time.Duration {
	if config.ENV.DASHDialTimeout != "" {
		envVal, err := strconv.ParseInt(config.ENV.DASHDialTimeout, 10, 64)
		if err == nil {
			return time.Duration(envVal) * time.Second
		}
	}

	return DefaultDialTimeout
}

// DockerPassword returns the docker password from the environment.
func (config *Config) DockerPassword() string {
	return config.ENV.DockerPassword
}

// CNBCredentials retrurns CNB credentials from the environment
func (config *Config) CNBCredentials() (map[string]interface{}, error) {
	if config.ENV.CNBCredentials == "" {
		return nil, nil
	}

	creds := map[string]interface{}{}

	if err := json.Unmarshal([]byte(config.ENV.CNBCredentials), &creds); err != nil {
		return nil, err
	}

	return creds, nil
}

// Experimental returns whether or not to run experimental CLI commands. This
// is based on the following:
//  1. The $DASH_CLI_EXPERIMENTAL environment variable if set
//  2. Defaults to false
func (config *Config) Experimental() bool {
	if config.ENV.Experimental != "" {
		envVal, err := strconv.ParseBool(config.ENV.Experimental)
		if err == nil {
			return envVal
		}
	}

	return false
}

// HTTPSProxy returns the proxy url that the CLI should use. The url is based
// off of:
//  1. The $https_proxy environment variable if set
//  2. Defaults to the empty string
func (config *Config) HTTPSProxy() string {
	return config.ENV.HTTPSProxy
}

// LogLevel returns the global log level. The levels follow Logrus's log level
// scheme. This value is based off of:
//   - The $DASH_LOG_LEVEL and an int/warn/info/etc...
//   - Defaults to PANIC/0 (ie no logging)
func (config *Config) LogLevel() int {
	if config.ENV.DASHLogLevel != "" {
		envVal, err := strconv.ParseInt(config.ENV.DASHLogLevel, 10, 32)
		if err == nil {
			return int(envVal)
		}

		switch strings.ToLower(config.ENV.DASHLogLevel) {
		case "fatal":
			return 1
		case "error":
			return 2
		case "warn":
			return 3
		case "info":
			return 4
		case "debug":
			return 5
		}
	}

	return 0
}

// StagingTimeout returns the max time an application staging should take. The
// time is based off of:
//  1. The $DASH_STAGING_TIMEOUT environment variable if set
//  2. Defaults to the DefaultStagingTimeout
func (config *Config) StagingTimeout() time.Duration {
	if config.ENV.DASHStagingTimeout != "" {
		timeoutInMin, err := strconv.ParseFloat(config.ENV.DASHStagingTimeout, 64)
		timeoutInSec := int64(timeoutInMin * 60)
		if err == nil {
			return time.Duration(timeoutInSec) * time.Second
		}
	}

	return DefaultStagingTimeout
}

// StartupTimeout returns the max time an application should take to start. The
// time is based off of:
//  1. The $DASH_STARTUP_TIMEOUT environment variable if set
//  2. Defaults to the DefaultStartupTimeout
func (config *Config) StartupTimeout() time.Duration {
	if config.ENV.DASHStartupTimeout != "" {
		timeoutInMin, err := strconv.ParseFloat(config.ENV.DASHStartupTimeout, 64)
		timeoutInSec := int64(timeoutInMin * 60)
		if err == nil {
			return time.Duration(timeoutInSec) * time.Second
		}
	}

	return DefaultStartupTimeout
}

func (config *Config) B3TraceID() string {
	if config.ENV.DASHB3TraceID == "" {
		config.ENV.DASHB3TraceID = trace.GenerateUUIDTraceID()
	}
	return config.ENV.DASHB3TraceID
}
