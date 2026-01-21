package user

import (
	"fmt"
	"net/http"
)

type UserHandler struct{}

func NewUserHandler(router *http.ServeMux) {

}

func (handler UserHandler) GetById() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		fmt.Print(r.URL)

	}
}
