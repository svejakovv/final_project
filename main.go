package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"go_final_project/pkg/api"
	"go_final_project/pkg/db"
)

func main() {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile == "" {
		dbFile = "scheduler.db"
	}

	database, err := db.Init(dbFile)
	if err != nil {
		log.Fatalf("Ошибка инициализации БД: %v", err)
	}
	defer database.Close()

	api.DB = database

	http.HandleFunc("/api/signin", api.SigninHandler)

	webDir := "./web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	http.HandleFunc("/api/nextdate", api.AuthMiddleware(api.NextDateHandler))
	http.HandleFunc("/api/task", api.AuthMiddleware(api.TaskHandler))
	http.HandleFunc("/api/tasks", api.AuthMiddleware(api.TasksHandler))
	http.HandleFunc("/api/task/done", api.AuthMiddleware(api.TaskDoneHandler))

	fmt.Printf("Сервер запущен на порту %s, БД: %s\n", port, dbFile)

	if os.Getenv("TODO_PASSWORD") != "" {
		fmt.Println("Режим аутентификации: ВКЛЮЧЕН")
	} else {
		fmt.Println("Режим аутентификации: ВЫКЛЮЧЕН (пароль не задан)")
	}

	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
