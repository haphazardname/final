package api

import (
	"encoding/json"
	"log"
	"net/http"
)

// Init регистрирует все API-обработчики
func Init() {

	log.Println("Инициализируем API‑обработчики...")

	http.HandleFunc("/api/nextdate", nextDayHandler)
	http.HandleFunc("/api/task", taskHandler)
	http.HandleFunc("/api/tasks", TasksHandler)
	http.HandleFunc("/api/task/done", doneTaskHandler)

	log.Println("Завершена регистрация API‑обработчиков.")

}

// writeJson конвертирует данные в JSON и отправляет их в ответ
func writeJson(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "Ошибка при сериализации данных", http.StatusInternalServerError)
	}
}
