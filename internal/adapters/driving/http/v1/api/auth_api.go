package api

import (
	"context"
	"net/http"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpreq"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/httpres"
	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/http/v1/dto"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/auth"
)

// authentication is what this handler needs from the use cases that let users in.
type authentication interface {
	Login(ctx context.Context, in auth.LoginInput) (token string, err error)
}

type AuthHandler struct {
	uc authentication
}

func NewAuthHandler(uc authentication) *AuthHandler {
	return &AuthHandler{uc: uc}
}

// RegisterRoutes hands each route to handle, which mounts it under its group.
func (ah *AuthHandler) RegisterRoutes(handle func(method, path string, h http.HandlerFunc)) {
	handle(http.MethodPost, "/login", ah.login)
}

// @Summary Log in
// @Description Checks a username and password and returns a token
// @Tags Auth
// @Accept json
// @Produce json
// @Param body body dto.LoginRequest true "Username and password"
// @Success 200 {object} httpres.SuccessResponse{data=dto.LoginResponse}
// @Failure 400 {object} httpres.ErrorResponse
// @Failure 401 {object} httpres.ErrorResponse "wrong username or password"
// @Failure 429 {object} httpres.ErrorResponse
// @Failure 500 {object} httpres.ErrorResponse
// @Router /v1/auth/login [post]
func (ah *AuthHandler) login(w http.ResponseWriter, r *http.Request) {
	var reqData dto.LoginRequest
	if err := httpreq.Decode(w, r, &reqData); err != nil {
		httpres.Err(w, r, err)
		return
	}

	token, err := ah.uc.Login(r.Context(), auth.LoginInput{
		Username: reqData.Username,
		Password: reqData.Password,
	})
	if err != nil {
		httpres.Err(w, r, err)
		return
	}

	httpres.OK(w, r, &dto.LoginResponse{Token: token}, "logged in")
}
