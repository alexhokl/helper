package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

// useTempHome points the user configuration directory to a temporary
// directory and resets viper and the default configuration file path.
func useTempHome(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	viper.Reset()
	defaultConfigFilePath = ""
	t.Cleanup(func() {
		viper.Reset()
		defaultConfigFilePath = ""
	})
}

func assertConfigFile(t *testing.T, path, key, want string) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("configuration file %s not written: %v", path, err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("permissions of %s = %o, want 600", path, perm)
	}

	v := viper.New()
	v.SetConfigFile(path)
	if err := v.ReadInConfig(); err != nil {
		t.Fatalf("ReadInConfig() error = %v", err)
	}
	if got := v.GetString(key); got != want {
		t.Errorf("%s = %q, want %q", key, got, want)
	}
}

func TestWriteConfigCreatesMissingDefaultFile(t *testing.T) {
	useTempHome(t)

	ConfigureViper("", "write-config-app", false, "")
	viper.Set("token", "first")
	if err := WriteConfig(); err != nil {
		t.Fatalf("WriteConfig() error = %v", err)
	}

	configDir, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir() error = %v", err)
	}
	path := filepath.Join(configDir, "write-config-app", "config.yaml")
	assertConfigFile(t, path, "token", "first")

	// viper.WriteConfig works afterwards, as the file is now known
	viper.Set("token", "second")
	if err := viper.WriteConfig(); err != nil {
		t.Fatalf("viper.WriteConfig() after WriteConfig() error = %v", err)
	}
	assertConfigFile(t, path, "token", "second")
}

func TestWriteConfigExplicitMissingFile(t *testing.T) {
	useTempHome(t)

	path := filepath.Join(t.TempDir(), "nested", "custom.yaml")
	ConfigureViper(path, "write-config-app", false, "")
	viper.Set("token", "explicit")
	if err := WriteConfig(); err != nil {
		t.Fatalf("WriteConfig() error = %v", err)
	}
	assertConfigFile(t, path, "token", "explicit")
}

func TestWriteConfigWithoutConfigureViper(t *testing.T) {
	useTempHome(t)

	viper.Set("token", "x")
	if err := WriteConfig(); err == nil {
		t.Error("WriteConfig() without ConfigureViper: error = nil, want error")
	}
}
