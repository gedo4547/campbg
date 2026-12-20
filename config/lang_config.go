package config

var Examples LangConfig = example()

func example() LangConfig {
	gopaths := []RWPath{}
	gopaths = append(gopaths, RWPath{I: "example/read_path/example.proto", O: "example/write_path/"})
	cspaths := []RWPath{}
	cspaths = append(cspaths, RWPath{I: "example/read_path/example.proto", O: "example/write_path/"})
	rspaths := []RWPath{}
	rspaths = append(rspaths, RWPath{I: "example/read_path/example.proto", O: "example/write_path/"})

	return LangConfig{
		Gopaths: gopaths,
		Cspaths: cspaths,
		Rspaths: rspaths,
	}
}

type LangConfig struct {
	Gopaths []RWPath `json:"go"`
	Cspaths []RWPath `json:"cs"`
	Rspaths []RWPath `json:"rs"`
}
