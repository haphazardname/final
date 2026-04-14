package db

import (
	"database/sql"
	"fmt"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment,omitempty"`
	Repeat  string `json:"repeat,omitempty"`
}

// AddTask добавляет задачу в базу данных и возвращает идентификатор добавленной записи
func AddTask(task *Task) (int64, error) {
	var id int64
	query := "INSERT INTO scheduler (date, title, comment, `repeat`) VALUES (?, ?, ?, ?)"

	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, fmt.Errorf("ошибка при добавлении задачи: %w", err)
	}
	id, err = res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("ошибка при получении идентификатора последней вставленной записи: %w", err)
	}
	return id, nil
}

// Tasks извлекает список задач из базы данных с ограничением по количеству
func Tasks(limit int) ([]*Task, error) {
	var tasks []*Task

	query := "SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date ASC LIMIT ?"
	rows, err := DB.Query(query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var task Task
		if err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat); err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}

	// Проверка на ошибки после завершения перебора строк
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

// GetTask извлекает задачу из базы данных по идентификатору
func GetTask(id string) (*Task, error) {
	var task Task

	query := "SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?"
	err := DB.QueryRow(query, id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("Задача не найдена")
	}

	if err != nil {
		return nil, err
	}

	return &task, nil
}

// UpdateTask обновляет задачу в базе данных
func UpdateTask(task *Task) error {
	query := "UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?"
	res, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)

	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("Задача не найдена")
	}

	return nil
}

// UpdateDate обновляет дату задачи в базе данных
func UpdateDate(date string, id string) error {
	query := "UPDATE scheduler SET date = ? WHERE id = ?"
	res, err := DB.Exec(query, date, id)

	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("Задача не найдена")
	}

	return nil
}

// DeleteTask обновляет дату задачи в базе данных
func DeleteTask(id string) error {
	query := "DELETE FROM scheduler WHERE id = ?"
	res, err := DB.Exec(query, id)

	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if count == 0 {
		return fmt.Errorf("Задача не найдена")
	}

	return nil
}
