package api

import (
	"encoding/json"
	"final/pkg/db"
	"net/http"
	"regexp"
	"time"
)

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		handleGetTask(w, r)
	case http.MethodPut:
		handleUpdateTask(w, r)
	case http.MethodDelete:
		handleDeleteTask(w, r)

	default:
		http.Error(w, "метод не разрешен", http.StatusMethodNotAllowed)
	}
}

// addTaskHandler обрабатывает POST-запросы для добавления задач
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	task, valid := validTask(w, r)
	if valid {
		id, err := db.AddTask(task)
		if err != nil {
			writeJson(w, map[string]string{"error": "ошибка при добавлении задачи: " + err.Error()}, http.StatusInternalServerError)
			return
		}

		// Возвращаем идентификатор добавленной задачи
		writeJson(w, map[string]interface{}{"id": id}, http.StatusOK)
		return
	}

}

// handleGetTask обрабатывает GET-запрос для получения задачи по id
func handleGetTask(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "не указан идентификатор"}, http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, map[string]string{"error": "задача не найдена"}, http.StatusNoContent)
		return
	}
	writeJson(w, task, http.StatusOK)
}

// handleUpdateTask обрабатывает PUT-запрос для обновления задачи
func handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	task, valid := validTask(w, r)
	if valid {
		err := db.UpdateTask(task)
		if err != nil {
			writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
			return
		}
		writeJson(w, map[string]interface{}{}, http.StatusOK)
		return
	}
}

// handleUpdateTask обрабатывает DELETE-запрос для обновления задачи
func handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "не задан id"}, http.StatusBadRequest)
		return
	}
	err := db.DeleteTask(id)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()}, http.StatusInternalServerError)
		return
	}
	writeJson(w, map[string]interface{}{}, http.StatusOK)
}

// validTask выполняет проверку корректности задания (task) по форматам данных и обязательным свойствам
func validTask(w http.ResponseWriter, r *http.Request) (*db.Task, bool) {
	var task db.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "invalid JSON"}, http.StatusBadRequest)
		return nil, false
	}

	if task.Title == "" {
		writeJson(w, map[string]string{"error": "не указан заголовок задачи"}, http.StatusBadRequest)
		return nil, false
	}

	now := time.Now()
	if task.Date == "" {
		// если дата не заполнена, то указывем текущую
		task.Date = now.Format(DateFormat)
	} else {
		t, err := time.Parse(DateFormat, task.Date)
		if err != nil {
			writeJson(w, map[string]string{"error": "неверный формат даты"}, http.StatusBadRequest)
			return nil, false
		}

		// Проверяем, если дата задачи строго меньше текущей даты (убрала равенство, т.к. тесты не походят: в тестах если даты равны, то повторение не должно прибавляться)
		if afterNow(now, t) && now.Format(DateFormat) != t.Format(DateFormat) {
			if len(task.Repeat) == 0 {
				// Если правил повторения нет, устанавливаем сегодняшнюю дату
				task.Date = now.Format(DateFormat)
			} else {
				if !isValidRepeatFormat(task.Repeat) {
					writeJson(w, map[string]string{"error": "неверный формат правила повторения"}, http.StatusBadRequest)
					return nil, false
				}
				// В противном случае, вычисляем следующую дату
				next, err := NextDate(now, task.Date, task.Repeat)
				if err != nil {
					writeJson(w, map[string]string{"error": "ошибка при вычислении следующей даты"}, http.StatusInternalServerError)
					return nil, false
				}
				task.Date = next
			}
		}
	}
	return &task, true
}

// isValidRepeatFormat проверяет корректность выражения для настройки повторений
func isValidRepeatFormat(repeat string) bool {
	pattern := `^[d|y]([ ]\d{1,2})?$`
	re := regexp.MustCompile(pattern)
	return re.MatchString(repeat)
}
