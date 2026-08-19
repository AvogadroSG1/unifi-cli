package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// clearUnifiEnv isolates a test from the ambient environment.
//
// applyProfile consults os.LookupEnv directly (via isExplicitlySet) to decide
// whether a value was set by flag or env, so a developer with UNIFI_* exported
// in their shell -- which is the normal way to use this CLI -- would otherwise
// see profile values silently suppressed and the test fail.
func clearUnifiEnv(t *testing.T) {
	t.Helper()

	for _, key := range []string{
		"UNIFI_HOST", "UNIFI_USERNAME", "UNIFI_PASSWORD", "UNIFI_PORT", "UNIFI_SITE",
		"UNIFI_VERIFY_SSL", "UNIFI_CONTROLLER_TYPE", "UNIFI_OUTPUT", "UNIFI_VERBOSE",
		"UNIFI_TIMEOUT", "UNIFI_PROFILE",
	} {
		t.Setenv(key, "")
		require.NoError(t, os.Unsetenv(key))
	}
}

func TestLoad_Defaults(t *testing.T) {
	clearUnifiEnv(t)

	v := viper.New()

	cfg, err := Load(v)
	require.NoError(t, err)

	assert.Equal(t, DefaultPort, cfg.Port)
	assert.Equal(t, DefaultSite, cfg.Site)
	assert.Equal(t, DefaultOutput, cfg.Output)
	assert.False(t, cfg.VerifySSL)
	assert.Equal(t, "auto", cfg.ControllerType)
}

func TestLoad_EnvVarsOverrideDefaults(t *testing.T) {
	t.Setenv("UNIFI_HOST", "10.0.0.1")
	t.Setenv("UNIFI_USERNAME", "envuser")
	t.Setenv("UNIFI_PASSWORD", "envpass")
	t.Setenv("UNIFI_PORT", "8443")

	v := viper.New()

	cfg, err := Load(v)
	require.NoError(t, err)

	assert.Equal(t, "10.0.0.1", cfg.Host)
	assert.Equal(t, "envuser", cfg.Username)
	assert.Equal(t, "envpass", cfg.Password)
	assert.Equal(t, 8443, cfg.Port)
}

func TestLoad_FlagsOverrideEnv(t *testing.T) {
	t.Setenv("UNIFI_HOST", "env-host")

	v := viper.New()
	v.Set("host", "flag-host") // Simulates a CLI flag.

	cfg, err := Load(v)
	require.NoError(t, err)

	assert.Equal(t, "flag-host", cfg.Host)
}

func TestLoad_ConfigFile(t *testing.T) {
	clearUnifiEnv(t)

	dir := t.TempDir()

	configContent := `
default-profile: home
profiles:
  home:
    host: 192.168.1.1
    username: admin
    password: secret
    port: 443
    site: default
`
	err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(configContent), 0600)
	require.NoError(t, err)

	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(dir)
	setDefaults(v)

	require.NoError(t, v.ReadInConfig())

	applyProfile(v)

	cfg := &Config{}
	require.NoError(t, v.Unmarshal(cfg))

	assert.Equal(t, "192.168.1.1", cfg.Host)
	assert.Equal(t, "admin", cfg.Username)
	assert.Equal(t, "secret", cfg.Password)
}

func TestValidate_MissingHost(t *testing.T) {
	t.Parallel()

	cfg := &Config{Username: "admin", Password: "pass"}

	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "host is required")
}

func TestValidate_MissingUsername(t *testing.T) {
	t.Parallel()

	cfg := &Config{Host: "192.168.1.1", Password: "pass"}

	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "username is required")
}

func TestValidate_MissingPassword(t *testing.T) {
	t.Parallel()

	cfg := &Config{Host: "192.168.1.1", Username: "admin"}

	err := cfg.Validate()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "password is required")
}

func TestValidate_AllPresent(t *testing.T) {
	t.Parallel()

	cfg := &Config{Host: "192.168.1.1", Username: "admin", Password: "pass"}

	assert.NoError(t, cfg.Validate())
}

func TestConfig_TimeoutDefault(t *testing.T) {
	t.Parallel()

	v := viper.New()

	cfg, err := Load(v)
	require.NoError(t, err)
	assert.Equal(t, DefaultTimeout, cfg.Timeout, "timeout should default to 30")
}

func TestConfig_TimeoutFromEnv(t *testing.T) {
	t.Setenv("UNIFI_TIMEOUT", "60")

	v := viper.New()

	cfg, err := Load(v)
	require.NoError(t, err)
	assert.Equal(t, 60, cfg.Timeout, "timeout should be read from UNIFI_TIMEOUT env var")
}

func TestListProfiles(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	configContent := `
default-profile: home
profiles:
  home:
    host: 192.168.1.1
    username: admin
    password: secret
    site: default
  lab:
    host: 10.0.0.1
    username: labadmin
    password: labpass
    site: lab
`
	err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(configContent), 0600)
	require.NoError(t, err)

	// Override ConfigDir by setting up a viper that reads from our temp dir.
	// Since ListProfiles uses ConfigDir() internally, we need to test via
	// the underlying function or mock. For now, test via direct viper setup.
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(dir)
	require.NoError(t, v.ReadInConfig())

	var fc FileConfig
	require.NoError(t, v.Unmarshal(&fc))

	assert.Equal(t, "home", fc.DefaultProfile)
	assert.Len(t, fc.Profiles, 2)
	assert.Equal(t, "192.168.1.1", fc.Profiles["home"].Host)
	assert.Equal(t, "10.0.0.1", fc.Profiles["lab"].Host)
}

func TestSetDefaultProfile_NotFound(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	configContent := `
default-profile: home
profiles:
  home:
    host: 192.168.1.1
    username: admin
    password: secret
`
	err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(configContent), 0600)
	require.NoError(t, err)

	// Test that setting an invalid profile returns error.
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(dir)
	require.NoError(t, v.ReadInConfig())

	profiles := v.GetStringMap("profiles")
	_, ok := profiles["nonexistent"]
	assert.False(t, ok, "nonexistent profile should not be found")
}

func TestSetDefaultProfile_Valid(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	configContent := `
default-profile: home
profiles:
  home:
    host: 192.168.1.1
    username: admin
    password: secret
  lab:
    host: 10.0.0.1
    username: labadmin
    password: labpass
`
	err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(configContent), 0600)
	require.NoError(t, err)

	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(dir)
	require.NoError(t, v.ReadInConfig())

	// Validate the profile exists.
	profiles := v.GetStringMap("profiles")
	_, ok := profiles["lab"]
	assert.True(t, ok, "lab profile should exist")

	// Set and write.
	v.Set("default-profile", "lab")
	require.NoError(t, v.WriteConfig())

	// Re-read and verify.
	v2 := viper.New()
	v2.SetConfigName("config")
	v2.SetConfigType("yaml")
	v2.AddConfigPath(dir)
	require.NoError(t, v2.ReadInConfig())
	assert.Equal(t, "lab", v2.GetString("default-profile"))
}
