package main

import (
	"final/pkg/api"
	"final/pkg/db"
	"log"
	"net/http"
	"os"
)

func main() {
	// Получаем значение переменной окружения TODO_PORT
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540" // Значение по умолчанию, если переменная не установлена
	}

	// Инициализируем базу данных
	err := db.Init("scheduler.db")
	if err != nil {
		log.Fatalf("ошибка при инициализации базы данных: %v", err)
	}

	// Запускаем сервер
	log.Printf("Сервер запущен на http://localhost:%s/", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Printf("ошибка при запуске сервера: %v", err)
		os.Exit(1)
	}

	// Закрываем соединение с базой данных
	defer db.Close()

	// Указываем директорию для файлов
	webDir := "./web"

	api.Init()

	// Обработчик для корневого маршрута
	http.Handle("/", http.FileServer(http.Dir(webDir)))

}
