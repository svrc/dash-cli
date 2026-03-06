package configv3

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"time"

	"code.dash.sh/cli/v9/command/translatableerror"
	"golang.org/x/term"
)

func (c *Config) loadPluginConfig() error {
	pluginFilePath := filepath.Join(c.PluginHome(), "config.json")
	if _, err := os.Stat(pluginFilePath); os.IsNotExist(err) {
		c.pluginsConfig = PluginsConfig{
			Plugins: make(map[string]Plugin),
		}
	} else {
		var file []byte
		file, err = os.ReadFile(pluginFilePath)
		if err != nil {
			return err
		}

		err = json.Unmarshal(file, &c.pluginsConfig)
		if err != nil {
			return err
		}

		for name, plugin := range c.pluginsConfig.Plugins {
			plugin.Name = name
			c.pluginsConfig.Plugins[name] = plugin
		}
	}
	return nil
}

func GetDASHConfig() (*Config, error) {
	dashConfig, configErr := LoadConfig()
	if configErr != nil {
		if _, ok := configErr.(translatableerror.EmptyConfigError); !ok {
			return nil, configErr
		}
	}
	return dashConfig, nil
}

// LoadConfig loads the config from the .dash/config.json and os.ENV. If the
// config.json does not exists, it will use a default config in its place.
// Takes in an optional FlagOverride, will only use the first one passed, that
// can override the given flag values.
//
// The '.dash' directory will be read in one of the following locations on UNIX
// Systems:
//  1. $DASH_HOME/.dash if $DASH_HOME is set
//  2. $HOME/.dash as the default
//
// The '.dash' directory will be read in one of the following locations on
// Windows Systems:
//  1. DASH_HOME\.dash if DASH_HOME is set
//  2. HOMEDRIVE\HOMEPATH\.dash if HOMEDRIVE or HOMEPATH is set
//  3. USERPROFILE\.dash as the default
func LoadConfig(flags ...FlagOverride) (*Config, error) {
	err := removeOldTempConfigFiles()
	if err != nil {
		return nil, err
	}

	configFilePath := ConfigFilePath()

	config := Config{
		ConfigFile: JSONConfig{
			ConfigVersion: CurrentConfigVersion,
			Target:        DefaultTarget,
			ColorEnabled:  DefaultColorEnabled,
			PluginRepositories: []PluginRepository{{
				Name: DefaultPluginRepoName,
				URL:  DefaultPluginRepoURL,
			}},
		},
	}

	var jsonError error

	if _, err = os.Stat(configFilePath); err == nil || !os.IsNotExist(err) {
		var file []byte
		file, err = os.ReadFile(configFilePath)
		if err != nil {
			return nil, err
		}

		if len(file) == 0 {
			// TODO: change this to not use translatableerror
			jsonError = translatableerror.EmptyConfigError{FilePath: configFilePath}
		} else {
			var configFile JSONConfig
			err = json.Unmarshal(file, &configFile)
			if err != nil {
				return nil, err
			}
			if configFile.ConfigVersion == CurrentConfigVersion {
				config.ConfigFile = configFile
			}
		}
	}

	if config.ConfigFile.SSHOAuthClient == "" {
		config.ConfigFile.SSHOAuthClient = DefaultSSHOAuthClient
	}

	if config.ConfigFile.UAAOAuthClient == "" {
		config.ConfigFile.UAAOAuthClient = DefaultUAAOAuthClient
		config.ConfigFile.UAAOAuthClientSecret = DefaultUAAOAuthClientSecret
	}

	config.ENV = EnvOverride{
		BinaryName:       filepath.Base(os.Args[0]),
		DASHColor:          os.Getenv("DASH_COLOR"),
		DASHDialTimeout:    os.Getenv("DASH_DIAL_TIMEOUT"),
		DASHLogLevel:       os.Getenv("DASH_LOG_LEVEL"),
		DASHPassword:       os.Getenv("DASH_PASSWORD"),
		DASHPluginHome:     os.Getenv("DASH_PLUGIN_HOME"),
		DASHStagingTimeout: os.Getenv("DASH_STAGING_TIMEOUT"),
		DASHStartupTimeout: os.Getenv("DASH_STARTUP_TIMEOUT"),
		DASHTrace:          os.Getenv("DASH_TRACE"),
		DASHUsername:       os.Getenv("DASH_USERNAME"),
		DASHB3TraceID:      os.Getenv("DASH_B3_TRACE_ID"),
		DockerPassword:   os.Getenv("DASH_DOCKER_PASSWORD"),
		CNBCredentials:   os.Getenv("DASH_CNB_REGISTRY_CREDS"),
		Experimental:     os.Getenv("DASH_CLI_EXPERIMENTAL"),
		ForceTTY:         os.Getenv("FORCE_TTY"),
		HTTPSProxy:       os.Getenv("https_proxy"),
		Lang:             os.Getenv("LANG"),
		LCAll:            os.Getenv("LC_ALL"),
	}

	err = config.loadPluginConfig()
	if err != nil {
		return nil, err
	}

	if len(flags) > 0 {
		config.Flags = flags[0]
	}

	pwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	// Developer Note: The following is untested! Change at your own risk.
	isTTY := term.IsTerminal(int(os.Stdout.Fd()))
	terminalWidth := math.MaxInt32

	if isTTY {
		var err error
		terminalWidth, _, err = term.GetSize(int(os.Stdout.Fd()))
		if err != nil {
			return nil, err
		}
	}

	config.detectedSettings = detectedSettings{
		currentDirectory: pwd,
		terminalWidth:    terminalWidth,
		tty:              isTTY,
	}

	config.UserConfig = DynamicUserConfig{
		ConfigFile:           &config.ConfigFile,
		DefaultUserConfig:    DefaultUserConfig{ConfigFile: &config.ConfigFile},
		KubernetesUserConfig: KubernetesUserConfig{ConfigFile: &config.ConfigFile},
	}

	return &config, jsonError
}

func removeOldTempConfigFiles() error {
	oldTempFileNames, err := filepath.Glob(filepath.Join(configDirectory(), "temp-config?*"))
	if err != nil {
		return err
	}

	for _, oldTempFileName := range oldTempFileNames {
		fi, err := os.Lstat(oldTempFileName)
		if err != nil {
			// ignore if file doesn't exist anymore due to race conditions if multiple cli commands are running in parallel
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return err
		}
		// only delete old orphans which are not caught by the signal handler in WriteConfig
		if fi.ModTime().After(time.Now().Add(-5 * time.Minute)) {
			continue
		}
		err = os.Remove(oldTempFileName)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}

	return nil
}
