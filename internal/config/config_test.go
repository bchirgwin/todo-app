package config_test

import (
	"os"
	"reflect"
	"testing"

	"github.com/bchirgwin/todo-app/internal/config"
	_ "github.com/bchirgwin/todo-app/internal/testing_init"
)

func TestConfigLoad(t *testing.T) {
	origPort := os.Getenv("PORT")
	origStore := os.Getenv("STORE")
	origDBReset := os.Getenv("DB_RESET")

	defer func() {
		err := os.Setenv("PORT", origPort)
		if err != nil {
			t.Errorf("could not restore env var: %s", err)
		}
		err = os.Setenv("STORE", origStore)
		if err != nil {
			t.Errorf("could not restore env var: %s", err)
		}
		err = os.Setenv("DB_RESET", origDBReset)
		if err != nil {
			t.Errorf("could not restore env var: %s", err)
		}
	}()

	tests := map[string]struct {
		cmdArgs     []string
		testEnvFile string
		want        config.Config
	}{
		"Default Values": {
			cmdArgs:     []string{},
			testEnvFile: "testdata\\.env.empty.test",
			want: config.Config{
				Port:     config.DEFAULT_PORT,
				Store:    config.DEFAULT_STORE,
				DbReset:  config.DEFAULT_DB_RESET,
				Filename: "todos.db",
			},
		},
		"PORT from cmd arg": {
			cmdArgs:     []string{"-port=9999"},
			testEnvFile: "testdata\\.env.empty.test",
			want: config.Config{
				Port:     9999,
				Store:    "sqlite",
				DbReset:  "0",
				Filename: "todos.db",
			},
		},
		"STORE from cmd arg": {
			cmdArgs:     []string{"-storage=slice"},
			testEnvFile: "testdata\\.env.empty.test",
			want: config.Config{
				Port:     3000,
				Store:    "slice",
				DbReset:  "0",
				Filename: "todos-slice.json",
			},
		},
		"DbReset from cmd arg": {
			cmdArgs:     []string{"-dbreset=1"},
			testEnvFile: "testdata\\.env.empty.test",
			want: config.Config{
				Port:     3000,
				Store:    "sqlite",
				DbReset:  "1",
				Filename: "todos.db",
			},
		},
		"settings from env": {
			cmdArgs:     []string{},
			testEnvFile: "testdata\\.env.config.test",
			want: config.Config{
				Port:     4242,
				Store:    "map",
				DbReset:  "1",
				Filename: "todos-map.json",
			},
		},
		"flags override env": {
			cmdArgs:     []string{"-port=7777", "-storage=slice", "-dbreset=0"},
			testEnvFile: "testdata\\.env.config.test",
			want: config.Config{
				Port:     7777,
				Store:    "slice",
				DbReset:  "0",
				Filename: "todos-slice.json",
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			os.Unsetenv("PORT")
			os.Unsetenv("STORE")
			os.Unsetenv("DB_RESET")

			os.Args = append([]string{"test-app"}, tc.cmdArgs...)
			settings, err := config.LoadConfig(tc.testEnvFile)
			if err != nil {
				t.Fatalf("LoadConfig: %v", err)
			}
			//settings.LoadConfig(tc.testEnvFile)

			if !reflect.DeepEqual(settings, tc.want) {
				t.Errorf("\ngot:\n%v\nwant:\n%v", settings, tc.want)
			}
		})
	}
}
