package api

import (
	"encoding/json"
	"final/pkg/db"
	"net/http"
	"time"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

// doneTaskHandler обрабатывает запросы к api/done
func doneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		err := ErrorResponse{Error: "не задан id"}
		json.NewEncoder(w).Encode(err)
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		err := ErrorResponse{Error: "задача не найдена"}
		json.NewEncoder(w).Encode(err)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	if task.Repeat == "" {
		// Удаляем задачу, если нет  повторений
		err = db.DeleteTask(id)
		if err != nil {
			err := ErrorResponse{Error: "не удалось удалить задачу"}
			json.NewEncoder(w).Encode(err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(struct{}{}) // Возвращаем пустой JSON
		return
	}

	// Если задача периодическая - рассчитываем следующую дату
	nextDate, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		jsonErr := ErrorResponse{Error: "ошибка при расчёте следующей даты"}
		json.NewEncoder(w).Encode(jsonErr)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	// Обновляем дату у задания в базе данных
	err = db.UpdateDate(nextDate, id)
	if err != nil {
		err := ErrorResponse{Error: "не удалось установить следующую дату посторения"}
		json.NewEncoder(w).Encode(err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(struct{}{}) // Возвращаем пустой JSON
}
