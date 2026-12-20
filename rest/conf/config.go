package conf

import (
	"fmt"

	"github.com/mateothegreat/chefanna-config/config"
	paseto "github.com/mateothegreat/go-jwt-paseto"
	"github.com/mateothegreat/multilog"
)

var Config *Conf
var PasetoKeys *paseto.PasetoKeys

type Conf struct {
	config.BaseConfig `yaml:",inline"`
	Session           struct {
		Duration int `yaml:"duration" env:"DURATION" env-default:"24" required:"false"`
	} `yaml:"session" env-prefix:"SESSION_" required:"false"`
	CORS struct {
		AllowedOrigins string `yaml:"allowedOrigins" env:"ALLOWED_ORIGINS" env-default:"http://localhost:5173,http://localhost:4173,https://chefanna.co,https://www.chefanna.co" required:"false"`
	} `yaml:"cors" env-prefix:"CORS_" required:"false"`
}

func Init() {
	if Config != nil {
		return
	}

	cfg, err := config.GetConfig[Conf]("local")
	if err != nil {
		fmt.Printf("GetConfig error: %v\n", err)
		multilog.Fatal("conf", "could not load config", map[string]interface{}{"error": err.Error()})
	}
	Config = cfg

	keys, err := paseto.InitializeKeys(Config.Sessions.PrivateKey, Config.Sessions.PublicKey)
	if err != nil {
		fmt.Printf("InitializeKeys error: %v\n", err)
		multilog.Fatal("conf", "could not initialize keys", map[string]interface{}{"error": err.Error()})
	}
	PasetoKeys = keys

	multilog.Debug("conf", "configuration loaded", map[string]interface{}{
		"environment": Config.Environment.Name,
		"port":        Config.Port,
	})
}
