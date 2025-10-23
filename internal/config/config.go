package config

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

const DEFAULT_PORT = 3000
const DEFAULT_STORE = "sqlite"
const DEFAULT_DB_RESET = "0"

type ConfigSetting interface {
	GetSetting(name string) string
}

type Config struct {
	Port     int
	Store    string
	Filename string
	DbReset  string
}

func DefaultFilename(store string) (string, error) {
	defaultFn := map[string]string{
		"sqlite": "todos.db",
		"slice":  "todos-slice.json",
		"map":    "todos-map.json",
	}

	if fn, ok := defaultFn[store]; ok {
		return fn, nil
	}
	return "", errors.New("invalid store type")
}

func LoadConfig(envPath string) (Config, error) {
	var cfg Config

	if envPath == "" {
		envPath = ".env"
	}

	// flagset
	var flagConfig Config
	fs := flag.NewFlagSet("config", flag.ExitOnError)

	fs.IntVar(&flagConfig.Port, "port", 0, "Port to listen on")
	fs.StringVar(&flagConfig.Store, "storage", "", "Database to storage")
	fs.StringVar(&flagConfig.DbReset, "dbreset", "", "Database to reset")
	fs.StringVar(&flagConfig.Filename, "filename", "", "Filename to store to")
	if len(os.Args) >= 2 {
		err := fs.Parse(os.Args[1:])
		if err != nil {
			return Config{}, err
		}
	}

	// env
	err := godotenv.Load(envPath)
	if err != nil {
		return Config{}, errors.New("error loading .env file")
	}

	var envConfig Config

	portStr := os.Getenv("PORT")
	if portStr != "" {
		envConfig.Port, err = strconv.Atoi(portStr)
		if err != nil {
			return Config{}, errors.New(fmt.Sprintf("error converting $PORT=%s to int", portStr))
		}
	}

	envConfig.Store = os.Getenv("STORE")
	envConfig.DbReset = os.Getenv("DB_RESET")
	envConfig.Filename = os.Getenv("DB_FILENAME")
	if portStr != "" {
		cfg.Port, err = strconv.Atoi(portStr)
		if err != nil {
		}
	}

	cfg.Port = cmp.Or(flagConfig.Port, envConfig.Port, DEFAULT_PORT)
	cfg.Store = cmp.Or(flagConfig.Store, envConfig.Store, DEFAULT_STORE)
	cfg.DbReset = cmp.Or(flagConfig.DbReset, envConfig.DbReset, DEFAULT_DB_RESET)
	defaultFilename, err := DefaultFilename(cfg.Store)
	if err != nil {
		return Config{}, err
	}
	cfg.Filename = cmp.Or(flagConfig.Filename, envConfig.Filename, defaultFilename)

	return cfg, nil
}
