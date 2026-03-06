package configv3

type DASHOnK8s struct {
	Enabled  bool   `json:"Enabled"`
	AuthInfo string `json:"AuthInfo"`
}

func (config *Config) IsDASHOnK8s() bool {
	return config.ConfigFile.DASHOnK8s.Enabled
}
