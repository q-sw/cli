package git

import (
	"log"
	"os"
	"path/filepath"

	"github.com/charmbracelet/bubbles/list"
	"github.com/q-sw/cli/internal/utils"
	"github.com/spf13/viper"
)

var listSelectorFunc = utils.List

// SetListSelectorFunc allows overriding utils.List in tests.
func SetListSelectorFunc(f func([]list.Item) string) func([]list.Item) string {
	old := listSelectorFunc
	listSelectorFunc = f
	return old
}

func SwitchConfig(configName string) error {
	configs, err := utils.FetchFiles("gitConfigPath")
	if err != nil {
		return err
	}
	configPath := viper.GetString("gitConfigPath")

	homeDir, err := utils.GetHomeDir()
	if err != nil {
		return err
	}

	var choice string
	if configName == "" {
		choice = filepath.Join(configPath, listSelectorFunc(configs))

	} else {
		choice = filepath.Join(configPath, configName)
	}

	err = os.Remove(filepath.Join(homeDir, ".gitconfig"))
	if err != nil {
		log.Println(err)
		return err
	}
	err = os.Symlink(choice, filepath.Join(homeDir, ".gitconfig"))
	if err != nil {
		log.Println("error to create symlink")
		return err
	}
	log.Printf("%s is enabled\n", choice)
	return nil
}

func GetCurrentConfig() (string, error) {
	homeDir, err := utils.GetHomeDir()
	if err != nil {
		return "", err
	}
	config, err := os.Readlink(filepath.Join(homeDir, ".gitconfig"))
	if err != nil {
		return "", err
	}
	_, c := filepath.Split(config)

	return c, nil
}
