package server

type Config struct {
	Namespace string `ini:"namespace"`
	Name      string `ini:"name"`
	Version   string `ini:"version"`
	Env       string `ini:"env"`
	Protocol  string `ini:"protocol"`
	Port      int    `ini:"port"`
}
