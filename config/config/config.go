package config

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"

	"github.com/ilyakaznacheev/cleanenv"
	"gopkg.in/yaml.v3"
)

type BaseConfig struct {
	Port        int `yaml:"port" env:"PORT" env-default:"8888" required:"false"`
	Environment struct {
		Name          string `yaml:"name" env:"NAME"`
		Containerized bool   `yaml:"containerized" env:"CONTAINERIZED" env-default:"false" required:"false"`
	} `yaml:"environment" env-prefix:"ENVIRONMENT_"`
	API struct {
		BaseURL string `yaml:"baseUrl" env:"BASE_URL" required:"false"`
	} `yaml:"api" env-prefix:"API_" required:"false"`
	Database struct {
		URI string `yaml:"uri" env:"URI" required:"false"`
	} `yaml:"database" env-prefix:"DATABASE_" required:"false"`
	Sessions struct {
		PrivateKey string `yaml:"privateKey" env:"PRIVATE_KEY" required:"false"`
		PublicKey  string `yaml:"publicKey" env:"PUBLIC_KEY" required:"false"`
	} `yaml:"sessions" env-prefix:"SESSIONS_" required:"false"`
}

func GetConfig[T any](env string) (*T, error) {
	baseFile := findFile(fmt.Sprintf(".env.%s.base.yaml", env))
	serviceFile := findFile(fmt.Sprintf(".env.%s.yaml", env))

	var base BaseConfig
	if baseFile != "" {
		if err := decodeYAML(baseFile, &base); err != nil {
			return nil, err
		}
	}
	if serviceFile != "" {
		if err := decodeYAML(serviceFile, &base); err != nil {
			return nil, err
		}
	}
	if err := cleanenv.ReadEnv(&base); err != nil {
		return nil, fmt.Errorf("read env base: %w", err)
	}

	var cfg T
	if serviceFile != "" {
		if err := decodeYAML(serviceFile, &cfg); err != nil {
			return nil, err
		}
	}

	mergeValues(reflect.ValueOf(&base).Elem(), reflect.ValueOf(&cfg).Elem())

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("read env service: %w", err)
	}

	sources := make([]string, 0, 3)
	if baseFile != "" {
		sources = append(sources, baseFile)
	}
	if serviceFile != "" {
		sources = append(sources, serviceFile)
	}
	sources = append(sources, "environment variables")

	if missing, err := MissingProperties(&base); err != nil {
		return nil, err
	} else if len(missing) > 0 {
		return nil, &ValidationError{Environment: env, Sources: sources, Fields: missing}
	}

	if missing, err := MissingProperties(&cfg); err != nil {
		return nil, err
	} else if len(missing) > 0 {
		return nil, &ValidationError{Environment: env, Sources: sources, Fields: missing}
	}

	return &cfg, nil
}

func findFile(name string) string {
	for _, dir := range []string{".", "..", "../.."} {
		path := filepath.Join(dir, name)
		if _, err := os.Stat(path); err == nil {
			return path
		}
	}
	return ""
}

func decodeYAML(path string, target any) error {
	f, err := os.Open(path)
	if err != nil {
		return &ParseError{Source: path, Err: err}
	}
	defer f.Close()

	if err := yaml.NewDecoder(f).Decode(target); err != nil && err != io.EOF {
		return &ParseError{Source: path, Err: err}
	}
	return nil
}

func mergeValues(src, dst reflect.Value) {
	if src.Kind() != reflect.Struct || dst.Kind() != reflect.Struct {
		return
	}

	for i := 0; i < dst.NumField(); i++ {
		df := dst.Type().Field(i)
		if df.Type == src.Type() && df.Anonymous {
			dVal := dst.Field(i)
			mergeValues(src, dVal)
		}
	}

	for i := 0; i < src.NumField(); i++ {
		srcField := src.Type().Field(i)
		if !srcField.IsExported() {
			continue
		}
		
		dVal := dst.FieldByName(srcField.Name)
		if !dVal.IsValid() || dVal.Type() != srcField.Type {
			continue
		}

		sVal := src.Field(i)

		if sVal.Kind() == reflect.Struct {
			mergeValues(sVal, dVal)
		} else {
			if dVal.IsZero() && !sVal.IsZero() {
				dVal.Set(sVal)
			}
		}
	}
}
