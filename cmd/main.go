package main

import (
	"fmt"
	"net/http"
	"server/configs"
	"server/internal/auth"
	"server/internal/link"
	"server/internal/user"
	"server/pkg/db"
	"server/pkg/middleware"
)

func main() {
	conf := configs.LoadConfig()
	db := db.NewDb(conf)
	router := http.NewServeMux()

	// Repositories

	linkRepository := link.NewLinkRepository(db)

	userRepository := user.NewUserRepository(db)

	// Services

	authService := auth.NewAuthService(userRepository)

	// Handlers
	auth.NewAuthHandler(router, auth.AuthHandlerDeps{
		AuthConfig:  &conf.Auth,
		AuthService: authService,
	})
	user.NewUserHandler(router)

	link.NewLinkHandler(router, link.LinkHandlerDeps{
		LinkRepository: linkRepository,
	})
	// Middleware

	stack := middleware.Chane(
		middleware.CORS,
		middleware.Logging,
	)

	// Server start
	server := http.Server{
		Addr:    ":4000",
		Handler: stack(router),
	}
	fmt.Println("Server is listening on port 4000")
	server.ListenAndServe()
}
