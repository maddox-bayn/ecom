package user

import (
	"net/http"
	"testing"

	"github.com/maddox-bayn/ecom/types"
)

func TestUserServiceHandlers(t *testing.T) {
	userStore := &mockUserStore{}
	handler := NewHandler(userStore)

	t.Run("should failif the user paylaod is invalid", func(t *testing.T) {
		payload := types.RegisterUserPayload{
			FirstName: user,
			LastName:  123,
			Email:     "",
			Password:  asd,
		}
		req, err := http.NewRequest(http.MethodPost, "/register", payload)
	})
}

type mockUserStore struct{}

func (m *mockUserStore) GetUserByEmail(email string) (*types.User, error) {
	return nil, nil
}

func (m *mockUserStore) GetUserByID(id int) (*types.User, error) {
	return nil, nil
}

func (m *mockUserStore) CreateUser(types.User) error {
	return nil
}
