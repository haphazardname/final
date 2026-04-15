package api

import (
	"final/pkg/db"
	"net/http"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// TasksHandler: GET-запросы для получения списка задач
func TasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(MaxTasks)
	if err != nil {
		writeJson(w, map[string]string{"error": "Ошибка при получении задач: " + err.Error()}, http.StatusInternalServerError)
		return
	}

	// Если задач нет - возвращаем пустой слайс
	if tasks == nil {
		tasks = []*db.Task{}
	}

	// Возвращаем задачи в формате JSON
	writeJson(w, TasksResp{
		Tasks: tasks,
	}, http.StatusOK)
}
