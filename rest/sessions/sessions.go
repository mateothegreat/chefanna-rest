package sessions

import (
	"fmt"
	"time"

	"github.com/mateothegreat/chefanna-rest/conf"
	"github.com/mateothegreat/chefanna-rest/database"
	types "github.com/mateothegreat/chefanna-types"
	paseto "github.com/mateothegreat/go-jwt-paseto"
)

func Issue(userID string) (string, error) {
	session := types.Session{
		UserID: userID,
	}

	if err := database.DB.Create(&session).Error; err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}

	exp := time.Now().Add(time.Duration(conf.Config.Session.Duration) * time.Hour)
	token := paseto.PasetoSign(conf.PasetoKeys.PrivateKey, types.Session{ID: session.ID}, exp)
	return token, nil
}
