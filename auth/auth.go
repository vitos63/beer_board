package auth

import (
	"beer_board/repo"
	"github.com/alexedwards/scs/v2"
	"github.com/gin-gonic/gin"
	"encoding/json"
)


type AuthSerice struct {
	UserRepo *repo.UserRepository
	SessionRepo *repo.SessionRepo

}

func (service *AuthSerice) Login (userName string, password string, ctx *gin.Context) (string, error){
	user, err := service.UserRepo.CheckUser(userName, password)
	data, err := json.Marshal(map[string]any{"userID": user.ID})
	if err != nil {
		return "", err
	}
	session := scs.New()
	err = session.RenewToken(ctx)
	if err != nil {
		return "", err
	}
	token := session.Token(ctx)
	err = service.SessionRepo.CreateToken(token, data)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (service *AuthSerice) Logout (token string) error {
	err := service.SessionRepo.DeleteToken(token)
	if err != nil {
		return err
	}
	return nil
}

func (service *AuthSerice) ValidateSession (token string) (bool, error) {
	return service.SessionRepo.ValidateToken(token)
}