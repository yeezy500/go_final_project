package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
	"log"

	"go_final_project/pkg/db"
)

// проверка корректности task.Done
func checkDate(task *db.Task) error {
	now := time.Now()
	today := now.Format(DateFormat)

	if task.Date == "" {
		task.Date = today
	}

	if _, err := time.Parse(DateFormat, task.Date); err != nil {
		return errors.New("некорректная дата")
	}

	if task.Repeat != "" {
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
		if task.Date < today {
			task.Date = next
		}
	} else if task.Date < today {
		task.Date = today
	}

	return nil
}

// обработчик для добавления задачи
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, map[string]string{"error": "некорректный формат JSON"}, http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(task.Title) == "" {
		writeJson(w, map[string]string{"error": "не указан заголовок задачи"}, http.StatusBadRequest)
		return
	}

	if err := checkDate(&task); err != nil {
		writeJson(w, map[string]string{"error": err.Error()}, http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		log.Printf("ошибка добавления задачи в БД: %v", err)
		writeJson(w, map[string]string{"error": "Внутренняя ошибка"}, http.StatusInternalServerError)
		return
	}

	writeJson(w, map[string]int64{"id": id}, http.StatusOK)
}
