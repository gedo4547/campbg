package main

import (
	"campbg/config"
	"campbg/parser"
)

func main() {

	config, err := config.ReadConfig()
	if err != nil {
		println(err.Error())
		return
	}
	parser.Start(config)

	// if len(config.Cspaths) > 0 {
	// 	parser.ParseCS(config.Cspaths)
	// }

	// if len(config.Gopaths) > 0 {
	// 	parser.ParseGo(config.Gopaths)
	// }

	// if len(config.Rspaths) > 0 {
	// 	parser.ParseRs(config.Rspaths)
	// }
}
