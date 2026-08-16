package config

import "os"

const (
	DataPathEnv     = "BOOKKEEPING_DATA"
	DefaultDataPath = "data/ledger.json"
)

type Options struct {
	DataPath string
}

func ResolveDataPath(flagValue string) string {
	if flagValue != "" {
		return flagValue
	}
	if envValue := os.Getenv(DataPathEnv); envValue != "" {
		return envValue
	}
	return DefaultDataPath
}
