package auth

import (
	"crypto/rand"
	"beer_board/repo"
	"encoding/json"
)


type AuthSerice struct {
	UserRepo *repo.UserRepository
	SessionRepo *repo.SessionRepo

}

func (service *AuthSerice) Login (userName string, password string) (string, error){
	user, err := service.UserRepo.CheckUser(userName, password)
	if err != nil {
		return "", err
	}

	data, err := json.Marshal(map[string]any{"userID": user.ID})
	if err != nil {
		return "", err
	}

	token := rand.Text()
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

func (service *AuthSerice) ValidateSession (token string) ([]byte, error) {
	return service.SessionRepo.ValidateToken(token)
}