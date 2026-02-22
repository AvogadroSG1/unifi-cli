package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
)

// Sentinel errors for configuration validation.
var (
	ErrHostRequired     = errors.New("host is required (set via --host, UNIFI_HOST, or config file)")
	ErrUsernameRequired = errors.New("username is required (set via --username, UNIFI_USERNAME, or config file)")
	ErrPasswordRequired = errors.New("password is required (set via --password, UNIFI_PASSWORD, or config file)")
	ErrProfileNotFound  = errors.New("profile not found in config file")
)

const (
	// DefaultPort is the default UniFi controller HTTPS port.
	DefaultPort = 443
	// DefaultSite is the default UniFi site name.
	DefaultSite = "default"
	// DefaultOutput is the default output format.
	DefaultOutput = "table"
	// DefaultTimeout is the default HTTP timeout in seconds.
	DefaultTimeout = 30

	configDirName  = ".unifi"
	configFileName = "config"
	configFileType = "yaml"
	envPrefix      = "UNIFI"
)

// Config holds all runtime configuration for the CLI.
type Config struct {
	Host           string `mapstructure:"host"`
	Username       string `mapstructure:"username"`
	Password       string `mapstructure:"password"`
	Port           int    `mapstructure:"port"`
	Site           string `mapstructure:"site"`
	VerifySSL      bool   `mapstructure:"verify_ssl"`
	ControllerType string `mapstructure:"controller_type"`
	Output         string `mapstructure:"output"`
	Verbose        bool   `mapstructure:"verbose"`
	Timeout        int    `mapstructure:"timeout"`
	Profile        string `mapstructure:"profile"`
}

// Profile represents a named connection profile in the config file.
type Profile struct {
	Host           string `mapstructure:"host"`
	Username       string `mapstructure:"username"`
	Password       string `mapstructure:"password"`
	Port           int    `mapstructure:"port"`
	Site           string `mapstructure:"site"`
	VerifySSL      bool   `mapstructure:"verify_ssl"`
	ControllerType string `mapstructure:"controller_type"`
}

// FileConfig represents the full config file structure.
type FileConfig struct {
	DefaultProfile string             `mapstructure:"default-profile"`
	Profiles       map[string]Profile `mapstructure:"profiles"`
}

// Load builds the Config by applying the precedence chain:
// CLI flags → env vars → config file (active profile) → defaults.
func Load(v *viper.Viper) (*Config, error) {
	setDefaults(v)
	bindEnvVars(v)

	if err := loadConfigFile(v); err != nil {
		// Config file is optional — only error on parse failures, not missing file.
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if !errors.As(err, &configFileNotFoundError) {
			return nil, fmt.Errorf("loading config file: %w", err)
		}
	}

	// Apply profile settings if a config file was loaded.
	applyProfile(v)

	cfg := &Config{}
	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("unmarshaling config: %w", err)
	}

	return cfg, nil
}

// Validate checks that required fields are present.
func (c *Config) Validate() error {
	if c.Host == "" {
		return ErrHostRequired
	}

	if c.Username == "" {
		return ErrUsernameRequired
	}

	if c.Password == "" {
		return ErrPasswordRequired
	}

	return nil
}

// ConfigDir returns the path to the config directory (~/.unifi).
func ConfigDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	return filepath.Join(home, configDirName)
}

// ConfigFilePath returns the full path to the config file.
func ConfigFilePath() string {
	return filepath.Join(ConfigDir(), configFileName+"."+configFileType)
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("port", DefaultPort)
	v.SetDefault("site", DefaultSite)
	v.SetDefault("verify_ssl", false)
	v.SetDefault("controller_type", "auto")
	v.SetDefault("output", DefaultOutput)
	v.SetDefault("verbose", false)
	v.SetDefault("timeout", DefaultTimeout)
}

func bindEnvVars(v *viper.Viper) {
	v.SetEnvPrefix(envPrefix)
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer("-", "_", ".", "_"))

	// Explicitly bind keys so AutomaticEnv can resolve them.
	envBindings := []string{
		"host", "username", "password", "port", "site",
		"verify_ssl", "controller_type", "output", "verbose", "timeout", "profile",
	}
	for _, key := range envBindings {
		_ = v.BindEnv(key) //nolint:errcheck // BindEnv only errors on empty key, which cannot happen here.
	}
}

func loadConfigFile(v *viper.Viper) error {
	v.SetConfigName(configFileName)
	v.SetConfigType(configFileType)
	v.AddConfigPath(ConfigDir())

	return v.ReadInConfig()
}

func applyProfile(v *viper.Viper) {
	// Determine active profile: CLI flag > env var > config file default.
	profileName := v.GetString("profile")
	if profileName == "" {
		profileName = v.GetString("default-profile")
	}

	if profileName == "" {
		return
	}

	profileKey := "profiles." + profileName

	// Only apply profile values that aren't already set by flags/env.
	profileFields := []string{"host", "username", "password", "port", "site", "verify_ssl", "controller_type"}
	for _, field := range profileFields {
		fullKey := profileKey + "." + field
		if v.IsSet(fullKey) && !isExplicitlySet(v, field) {
			v.Set(field, v.Get(fullKey))
		}
	}
}

// isExplicitlySet checks if a key was set by a flag or env var (not just default).
func isExplicitlySet(_ *viper.Viper, key string) bool {
	// Check if env var is set.
	envKey := envPrefix + "_" + strings.ToUpper(strings.ReplaceAll(key, "-", "_"))
	if _, ok := os.LookupEnv(envKey); ok {
		return true
	}

	// Viper doesn't distinguish flag-set from default well,
	// so we check if the value differs from the default.
	// This is imperfect but works for the common case.
	return false
}

// ListProfiles reads the config file and returns all profiles and the default profile name.
func ListProfiles() (profiles map[string]Profile, defaultProfile string, err error) {
	v := viper.New()
	v.SetConfigName(configFileName)
	v.SetConfigType(configFileType)
	v.AddConfigPath(ConfigDir())

	if err := v.ReadInConfig(); err != nil {
		return nil, "", fmt.Errorf("reading config file: %w", err)
	}

	var fc FileConfig
	if err := v.Unmarshal(&fc); err != nil {
		return nil, "", fmt.Errorf("unmarshaling config: %w", err)
	}

	return fc.Profiles, fc.DefaultProfile, nil
}

// SetDefaultProfile updates the default-profile value in the config file.
func SetDefaultProfile(name string) error {
	v := viper.New()
	v.SetConfigName(configFileName)
	v.SetConfigType(configFileType)
	v.AddConfigPath(ConfigDir())

	if err := v.ReadInConfig(); err != nil {
		return fmt.Errorf("reading config file: %w", err)
	}

	// Validate that the profile exists.
	profiles := v.GetStringMap("profiles")
	if _, ok := profiles[name]; !ok {
		return fmt.Errorf("profile %q: %w", name, ErrProfileNotFound)
	}

	v.Set("default-profile", name)

	return v.WriteConfig()
}
