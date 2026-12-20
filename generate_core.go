package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	files := map[string]string{
		"conf/config.go": `package conf

import (
	"github.com/mateothegreat/chefanna-config/config"
	paseto "github.com/mateothegreat/go-jwt-paseto"
	"github.com/mateothegreat/multilog"
)

var Config *Conf
var PasetoKeys *paseto.PasetoKeys

type Conf struct {
	config.BaseConfig ` + "`" + `yaml:",inline"` + "`" + `
	Session           struct {
		Duration int ` + "`" + `yaml:"duration" env:"DURATION" env-default:"24" required:"false"` + "`" + `
	} ` + "`" + `yaml:"session" env-prefix:"SESSION_" required:"false"` + "`" + `
	CORS struct {
		AllowedOrigins string ` + "`" + `yaml:"allowedOrigins" env:"ALLOWED_ORIGINS" env-default:"http://localhost:5173,http://localhost:4173,https://chefanna.co,https://www.chefanna.co" required:"false"` + "`" + `
	} ` + "`" + `yaml:"cors" env-prefix:"CORS_" required:"false"` + "`" + `
}

func Init() {
	if Config != nil {
		return
	}

	cfg, err := config.GetConfig[Conf]("local")
	if err != nil {
		multilog.Fatal("conf", "could not load config", map[string]interface{}{"error": err.Error()})
	}
	Config = cfg

	keys, err := paseto.InitializeKeys(Config.Sessions.PrivateKey, Config.Sessions.PublicKey)
	if err != nil {
		multilog.Fatal("conf", "could not initialize keys", map[string]interface{}{"error": err.Error()})
	}
	PasetoKeys = keys

	multilog.Debug("conf", "configuration loaded", map[string]interface{}{
		"environment": Config.Environment.Name,
		"port":        Config.Port,
	})
}
`,
		"util/rest.go": `package util

import (
	"github.com/labstack/echo/v5"
	"github.com/mateothegreat/multilog"
)

type ResponseError struct {
	Message string ` + "`" + `json:"message"` + "`" + `
}

func HandleException(c echo.Context, code int, message string, err error) error {
	fields := map[string]interface{}{
		"code":    code,
		"message": message,
	}
	if err != nil {
		fields["error"] = err.Error()
	}
	multilog.Error("util", "error handling request", fields)
	return c.JSON(code, ResponseError{Message: message})
}
`,
		"util/validation.go": `package util

import (
	"sync"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate
var once sync.Once

func GetValidator() *validator.Validate {
	once.Do(func() {
		validate = validator.New()
	})
	return validate
}
`,
		"cmd/keygen/main.go": `package main

import (
	"fmt"

	"aidanwoods.dev/go-paseto"
)

func main() {
	secret := paseto.NewV4AsymmetricSecretKey()
	fmt.Printf("sessions.privateKey: %s\n", secret.ExportHex())
	fmt.Printf("sessions.publicKey: %s\n", secret.Public().ExportHex())
}
`,
		"conf/config_test.go": `package conf

import (
	"os"
	"testing"
)

func TestConfigLayering(t *testing.T) {
	dir := t.TempDir()
	wd, _ := os.Getwd()
	os.Chdir(dir)
	defer os.Chdir(wd)

	os.WriteFile(".env.local.yaml", []byte(` + "`" + `
session:
  duration: 48
` + "`" + `), 0644)
	os.Setenv("SESSION_DURATION", "96")
	defer os.Unsetenv("SESSION_DURATION")

	// Call Init to test it (but config loading happens in GetConfig)
	// Actually we should test that Conf resolves correctly
	Config = nil
	// we skip paseto keys check if they are empty so we set dummy
	os.Setenv("SESSIONS_PRIVATE_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	os.Setenv("SESSIONS_PUBLIC_KEY", "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef")
	defer os.Unsetenv("SESSIONS_PRIVATE_KEY")
	defer os.Unsetenv("SESSIONS_PUBLIC_KEY")

	Init()
	if Config.Session.Duration != 96 {
		t.Errorf("expected 96, got %d", Config.Session.Duration)
	}
}
`,
		"util/rest_test.go": `package util

import (
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestHandleException(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)

	err := HandleException(c, 400, "bad request", errors.New("underlying"))
	if err != nil {
		t.Errorf("expected no error from handler, got %v", err)
	}
	if rec.Code != 400 {
		t.Errorf("expected 400, got %d", rec.Code)
	}
	if rec.Body.String() != ` + "`" + `{"message":"bad request"}` + "`" + `+"\n" {
		t.Errorf("unexpected body: %s", rec.Body.String())
	}
}
`,
		"util/validation_test.go": `package util

import (
	"testing"
)

func TestGetValidator(t *testing.T) {
	v1 := GetValidator()
	v2 := GetValidator()
	if v1 != v2 {
		t.Error("expected same instance")
	}
}
`,
	}

	for name, content := range files {
		dir := "/Users/mateo/workspace/chefanna.co/restskill/rest/" + name[:strings.LastIndex(name, "/")]
		os.MkdirAll(dir, 0755)
		err := os.WriteFile("/Users/mateo/workspace/chefanna.co/restskill/rest/"+name, []byte(content), 0644)
		if err != nil {
			panic(err)
		}
	}
	fmt.Println("wrote service-core files")
}
