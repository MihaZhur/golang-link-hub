package auth

import (
	"fmt"
	"net/http"
	"server/configs"
	"server/pkg/req"
	"server/pkg/res"
)

type AuthHandler struct {
	*configs.AuthConfig
	*AuthService
}
type AuthHandlerDeps struct {
	*configs.AuthConfig
	*AuthService
}

func NewAuthHandler(router *http.ServeMux, deps AuthHandlerDeps) {
	handler := &AuthHandler{
		AuthConfig:  deps.AuthConfig,
		AuthService: deps.AuthService,
	}

	router.HandleFunc("POST /auth/login", handler.Login())
	router.HandleFunc("POST /auth/register", handler.Register())
}

const rfc5322Regex = `^[a-zA-Z0-9.!#$%&'*+/=?^_\x60{|}~-]+@[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(?:\.[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`

func (handler AuthHandler) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		body, err := req.HandleBody[LoginRequest](&w, r)

		if err != nil {
			return
		}

		fmt.Println(body)

		data := LoginResponse{
			Token: "token",
		}

		res.Json(w, data, 200)
	}
}
func (handler AuthHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		body, err := req.HandleBody[RegisterRequest](&w, r)

		if err != nil {
			return
		}

		fmt.Println(body)

		data := RegisterResponse{
			Token: "token",
		}

		handler.AuthService.Register(body.Email, body.Password, body.Name)

		res.Json(w, data, 200)
	}
}
