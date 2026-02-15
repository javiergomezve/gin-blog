package main

import (
	"log"
	"os"

	"blog/cmd/app/handlers"
	"blog/cmd/app/routes"
	"blog/internal/sys/app"
	"blog/internal/sys/db"

	storage "blog/internal/storage/mongo"
)

func main() {
	app.Init()

	if err := db.Init(); err != nil {
		log.Fatalf("initializing database: %v", err)
	}
	defer db.Close()

	database := db.Database()

	// Crear repositorios
	postRepo := storage.NewPostRepo(database)
	userRepo := storage.NewUserRepo(database)
	commentRepo := storage.NewCommentRepo(database)
	categoryRepo := storage.NewCategoryRepo(database)
	tagRepo := storage.NewTagRepo(database)

	// Crear handlers con sus repositorios
	h := routes.Handlers{
		Post:     &handlers.PostHandler{Repo: postRepo},
		User:     &handlers.UserHandler{Repo: userRepo},
		Comment:  &handlers.CommentHandler{Repo: commentRepo, PostRepo: postRepo},
		Category: &handlers.CategoryHandler{Repo: categoryRepo},
		Tag:      &handlers.TagHandler{Repo: tagRepo},
	}

	router := routes.NewRouter(h)

	host := os.Getenv("HOST")
	if host == "" {
		host = ":3000"
	}

	app.Log.Printf("server listening on %s", host)
	if err := router.Run(host); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
