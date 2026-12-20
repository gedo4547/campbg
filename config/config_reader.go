package config

import (
	"encoding/json"
	"os"
)

func ReadConfig() (LangConfig, error) {
	// 读取当前目录下的 config.json 文件
	data, err := os.ReadFile("config.json")
	if err != nil {
		var z LangConfig
		return z, err
	}
	config := LangConfig{}
	err = json.Unmarshal(data, &config)
	if err != nil {
		var z LangConfig
		return z, err
	}
	return config, nil
}
