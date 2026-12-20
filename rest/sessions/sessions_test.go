package sessions

import (
	"os"
	"testing"

	corepaseto "aidanwoods.dev/go-paseto"
	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/database"
	types "github.com/mateothegreat/chefanna-types"
	paseto "github.com/mateothegreat/go-jwt-paseto"
)

func TestIssue(t *testing.T) {
	uri := os.Getenv("TEST_DATABASE_URI")
	if uri == "" {
		t.Skip("TEST_DATABASE_URI is empty")
	}
	err := database.Open(uri)
	if err != nil {
		t.Fatalf("database.Open failed: %v", err)
	}
	defer database.Disconnect()

	conf.Config = &conf.Conf{}
	conf.Config.Session.Duration = 1
	secret := corepaseto.NewV4AsymmetricSecretKey()
	conf.PasetoKeys = &paseto.PasetoKeys{
		PrivateKey: secret,
		PublicKey:  secret.Public(),
	}

	user := types.User{Email: "testissue@example.com"}
	database.DB.Create(&user)
	defer database.DB.Unscoped().Delete(&user)

	token, err := Issue(user.ID)
	if err != nil {
		t.Fatalf("Issue failed: %v", err)
	}
	if token == "" {
		t.Error("expected token")
	}

	var parsed types.Session
	parsed, err = paseto.PasetoParse[types.Session](conf.PasetoKeys.PrivateKey, token)
	if err != nil {
		t.Fatalf("PasetoParse failed: %v", err)
	}

	var session types.Session
	err = database.DB.First(&session, "id = ?", parsed.ID).Error
	if err != nil {
		t.Fatalf("session not found: %v", err)
	}
	if session.UserID != user.ID {
		t.Errorf("expected user ID %s, got %s", user.ID, session.UserID)
	}
}
