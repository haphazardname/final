package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// nextDayHandler обрабатывает запросы к /api/nextdate
func nextDayHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	var err error

	if nowStr != "" {
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			http.Error(w, "некорректная дата now", http.StatusBadRequest)
			return
		}
	} else {
		now = time.Now()
	}

	nextDate, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJson(w, map[string]string{"next_date": nextDate}, http.StatusOK)
}

// afterNow проверяет, является ли date больше чем now
func afterNow(date, now time.Time) bool {
	return date.After(now)
}

// NextDate вычисляет следующую дату на основе заданного правила повторения
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", errors.New("некорректная дата dstart")
	}

	if repeat == "" {
		return "", errors.New("параметр repeat не может быть пустым")
	}

	parts := strings.Split(repeat, " ")
	if len(parts) < 1 {
		return "", errors.New("неверный формат repeat")
	}

	rule := parts[0]
	switch rule {
	case "d":
		if len(parts) != 2 {
			return "", errors.New("не указан интервал в днях")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days < 1 || days > 400 {
			return "", errors.New("неверный интервал в днях")
		}

		for {
			date = date.AddDate(0, 0, days)
			if afterNow(date, now) {
				return date.Format(DateFormat), nil
			}
		}

	case "y":
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				return date.Format(DateFormat), nil
			}
		}

	default:
		return "", errors.New("неподдерживаемый формат")
	}
}
