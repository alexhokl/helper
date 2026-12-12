package cli

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/fatih/structs"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// GetOpenCommand returns the command and its required arguments according to
// the current operation system. On Windows it uses rundll32 rather than
// "cmd /C start", as cmd.exe treats characters such as & in a URL as command
// separators.
func GetOpenCommand(args ...string) (string, []string) {
	switch runtime.GOOS {
	case "windows":
		cmdArgs := []string{"url.dll,FileProtocolHandler"}
		cmdArgs = append(cmdArgs, args...)
		return "rundll32", cmdArgs
	case "darwin":
		return "open", args
	default:
		return "xdg-open", args
	}
}

func OpenInBrowser(url string) error {
	cmdName, cmdArgs := GetOpenCommand(url)
	_, errOpen := exec.Command(cmdName, cmdArgs...).Output() // #nosec G204
	if errOpen != nil {
		cmdParts := []string{cmdName}
		cmdParts = append(cmdParts, cmdArgs...)
		return fmt.Errorf("unable to complete command [%s] %w", strings.Join(cmdParts, " "), errOpen)
	}
	return nil
}

// defaultConfigFilePath is the configuration file used by WriteConfig when
// ConfigureViper did not find one.
var defaultConfigFilePath string

// ConfigureViper configures viper to read the configuration file at
// configFilePath or, if it is empty, config.<ext> in the directory
// <user config directory>/<applicationName>, and environment variables
// prefixed with environmentVariablePrefix (default: applicationName with "-"
// replaced by "_"). A missing configuration file is not an error; WriteConfig
// creates it.
func ConfigureViper(configFilePath string, applicationName string, verbose bool, environmentVariablePrefix string) {
	if environmentVariablePrefix == "" {
		environmentVariablePrefix = strings.ReplaceAll(applicationName, "-", "_")
	}

	if configFilePath != "" {
		defaultConfigFilePath = ""
		viper.SetConfigFile(configFilePath)
	} else {
		configDir, err := os.UserConfigDir()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		viper.AddConfigPath(filepath.Join(configDir, applicationName))
		viper.SetConfigName("config")
		defaultConfigFilePath = filepath.Join(configDir, applicationName, "config.yaml")
	}

	viper.SetEnvPrefix(environmentVariablePrefix)
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		if verbose {
			fmt.Println("Using config file:", viper.ConfigFileUsed())
		}
	}
}

// / BindFlagsAndEnvToViper binds the flags and environment variables to viper
// /
// / Example:
// / type config struct {
// /   Param1 string `mapstructure:"param1" structs:"param1" env:"PARAM1"`
// / }
// /
// / func init() {
// /    rootCmd.AddCommand(listCmd)
// /    flags := listCmd.Flags()
// /    flags.StringVar(&listOpts.format, "format", "Format")
// /    cli.BindFlagsAndEnvToViper(listCmd, listOpts)
// / }
func BindFlagsAndEnvToViper(cmd *cobra.Command, params any) (err error) {
	for _, field := range structs.Fields(params) {
		key := field.Tag("structs")
		env := field.Tag("env")
		err = viper.BindPFlag(key, cmd.Flags().Lookup(key))
		if err != nil {
			return err
		}
		err = viper.BindEnv(key, env)
		if err != nil {
			return err
		}
	}
	return nil
}

// LogUnableToMarkFlagAsRequired logs an error when unable to mark a flag as required
func LogUnableToMarkFlagAsRequired(flagName string, err error) {
	slog.Error(
		"unable to mark flag as required",
		slog.String("flag", flagName),
		slog.String("error", err.Error()),
	)
}

// WriteConfig saves the viper configuration to the configuration file in use.
// Unlike viper.WriteConfig, it also works when the file does not exist yet
// (such as on the first login of an application): the file is created at the
// path set by ConfigureViper, together with its directory. As the file may
// hold secrets such as OAuth tokens, it is made readable by the owner only.
func WriteConfig() error {
	path := viper.ConfigFileUsed()
	if path == "" {
		path = defaultConfigFilePath
	}
	if path == "" {
		return errors.New("configuration file is not set; call ConfigureViper first")
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("unable to create configuration directory of %s: %w", path, err)
	}
	if err := viper.WriteConfigAs(path); err != nil {
		return fmt.Errorf("unable to save configuration to %s: %w", path, err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return fmt.Errorf("unable to restrict permissions of %s: %w", path, err)
	}
	// later calls of viper.WriteConfig go to the same file
	viper.SetConfigFile(path)
	return nil
}
