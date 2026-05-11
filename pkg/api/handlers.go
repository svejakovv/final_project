package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"go_final_project/pkg/db"
	"go_final_project/pkg/nextdate"

	"github.com/jmoiron/sqlx"
)

const DefaultTasksLimit = 50

var DB *sqlx.DB

func sendJSONResponse(w http.ResponseWriter, data any, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, fmt.Sprintf(`{"error": "%s"}`, err.Error()), http.StatusInternalServerError)
	}
}

func sendError(w http.ResponseWriter, msg string, statusCode int) {
	sendJSONResponse(w, map[string]string{"error": msg}, statusCode)
}

func TaskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		sendError(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		sendError(w, "Не указан идентификатор", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(DB, id)
	if err != nil {
		sendError(w, "Задача не найдена", http.StatusNotFound)
		return
	}

	sendJSONResponse(w, task, http.StatusOK)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var t db.Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		sendError(w, "Ошибка десериализации JSON", http.StatusBadRequest)
		return
	}

	if t.ID == "" {
		sendError(w, "Не указан идентификатор задачи", http.StatusBadRequest)
		return
	}
	if t.Title == "" {
		sendError(w, "Не указан заголовок задачи", http.StatusBadRequest)
		return
	}

	now := time.Now().Truncate(24 * time.Hour)
	todayStr := now.Format(nextdate.DateFormat)

	if t.Date == "" {
		t.Date = todayStr
	}

	parsedDate, err := time.Parse(nextdate.DateFormat, t.Date)
	if err != nil {
		sendError(w, "Дата представлена в неверном формате", http.StatusBadRequest)
		return
	}

	if parsedDate.Before(now) {
		if t.Repeat == "" {
			t.Date = todayStr
		} else {
			next, err := nextdate.NextDate(time.Now(), t.Date, t.Repeat)
			if err != nil {
				sendError(w, err.Error(), http.StatusBadRequest)
				return
			}
			t.Date = next
		}
	} else {
		if t.Repeat != "" {
			_, err := nextdate.NextDate(parsedDate, t.Date, t.Repeat)
			if err != nil {
				sendError(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
	}

	err = db.UpdateTask(DB, t)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSONResponse(w, map[string]any{}, http.StatusOK)
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		sendError(w, "Не указан идентификатор", http.StatusBadRequest)
		return
	}

	err := db.DeleteTask(DB, id)
	if err != nil {
		sendError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSONResponse(w, map[string]any{}, http.StatusOK)
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendError(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	search := r.FormValue("search")
	tasks, err := db.GetTasks(DB, DefaultTasksLimit, search)
	if err != nil {
		sendError(w, "Ошибка при получении списка задач: "+err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSONResponse(w, map[string][]db.Task{"tasks": tasks}, http.StatusOK)
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var t db.Task

	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		sendError(w, "Ошибка десериализации JSON", http.StatusBadRequest)
		return
	}

	if t.Title == "" {
		sendError(w, "Не указан заголовок задачи", http.StatusBadRequest)
		return
	}

	now := time.Now().Truncate(24 * time.Hour)
	todayStr := now.Format(nextdate.DateFormat)

	if t.Date == "" {
		t.Date = todayStr
	}

	parsedDate, err := time.Parse(nextdate.DateFormat, t.Date)
	if err != nil {
		sendError(w, "Дата представлена в неверном формате", http.StatusBadRequest)
		return
	}

	if parsedDate.Before(now) {
		if t.Repeat == "" {
			t.Date = todayStr
		} else {
			next, err := nextdate.NextDate(time.Now(), t.Date, t.Repeat)
			if err != nil {
				sendError(w, err.Error(), http.StatusBadRequest)
				return
			}
			t.Date = next
		}
	} else {
		if t.Repeat != "" {
			_, err := nextdate.NextDate(parsedDate, t.Date, t.Repeat)
			if err != nil {
				sendError(w, err.Error(), http.StatusBadRequest)
				return
			}
		}
	}

	id, err := db.AddTask(DB, t)
	if err != nil {
		sendError(w, "Ошибка при добавлении в БД: "+err.Error(), http.StatusInternalServerError)
		return
	}

	sendJSONResponse(w, map[string]string{"id": strconv.FormatInt(id, 10)}, http.StatusOK)
}

func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	var err error

	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse(nextdate.DateFormat, nowStr)
		if err != nil {
			http.Error(w, "Invalid now date", http.StatusBadRequest)
			return
		}
	}

	next, err := nextdate.NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprint(w, next)
}

func TaskDoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sendError(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	id := r.FormValue("id")
	if id == "" {
		sendError(w, "Не указан идентификатор", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(DB, id)
	if err != nil {
		sendError(w, "Задача не найдена", http.StatusNotFound)
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(DB, id)
		if err != nil {
			sendError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		next, err := nextdate.NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			sendError(w, "Ошибка расчета следующей даты: "+err.Error(), http.StatusBadRequest)
			return
		}
		err = db.UpdateTaskDate(DB, id, next)
		if err != nil {
			sendError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	sendJSONResponse(w, map[string]any{}, http.StatusOK)
}
