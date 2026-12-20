package parser

import (
	"campbg/config"
	"fmt"
	"os"
	"path"
)

func Start(config config.LangConfig) {
	currentDir, err := os.Getwd()
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	if len(config.Cspaths) > 0 {
		for _, t_path := range config.Cspaths {
			path := path.Join(currentDir, t_path.I)
			_, err := os.Stat(path)
			if err == nil {

			} else {
			}
		}
	}

	if len(config.Gopaths) > 0 {

	}

	if len(config.Rspaths) > 0 {

	}
}

func parseCS(paths []config.RWPath) {
}

func parseGo(paths []config.RWPath) {
}

func parseRs(paths []config.RWPath) {
}
