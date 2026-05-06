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

var DB *sqlx.DB

func sendJSONResponse(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	json.NewEncoder(w).Encode(data)
}

func sendError(w http.ResponseWriter, msg string) {
	sendJSONResponse(w, map[string]string{"error": msg})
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
		sendError(w, "Метод не поддерживается")
	}
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		sendError(w, "Не указан идентификатор")
		return
	}

	task, err := db.GetTask(DB, id)
	if err != nil {
		sendError(w, "Задача не найдена")
		return
	}

	sendJSONResponse(w, task)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var t db.Task
	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		sendError(w, "Ошибка десериализации JSON")
		return
	}

	if t.ID == "" {
		sendError(w, "Не указан идентификатор задачи")
		return
	}
	if t.Title == "" {
		sendError(w, "Не указан заголовок задачи")
		return
	}

	now := time.Now().Truncate(24 * time.Hour)
	todayStr := now.Format(nextdate.DateFormat)

	if t.Date == "" {
		t.Date = todayStr
	}

	parsedDate, err := time.Parse(nextdate.DateFormat, t.Date)
	if err != nil {
		sendError(w, "Дата представлена в неверном формате")
		return
	}

	if parsedDate.Before(now) {
		if t.Repeat == "" {
			t.Date = todayStr
		} else {
			next, err := nextdate.NextDate(time.Now(), t.Date, t.Repeat)
			if err != nil {
				sendError(w, err.Error())
				return
			}
			t.Date = next
		}
	} else {
		if t.Repeat != "" {
			_, err := nextdate.NextDate(parsedDate, t.Date, t.Repeat)
			if err != nil {
				sendError(w, err.Error())
				return
			}
		}
	}

	err = db.UpdateTask(DB, t)
	if err != nil {
		sendError(w, err.Error())
		return
	}

	sendJSONResponse(w, map[string]any{})
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")
	if id == "" {
		sendError(w, "Не указан идентификатор")
		return
	}

	err := db.DeleteTask(DB, id)
	if err != nil {
		sendError(w, err.Error())
		return
	}

	sendJSONResponse(w, map[string]any{})
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.FormValue("search")
	limit := 50

	tasks, err := db.GetTasks(DB, limit, search)
	if err != nil {
		sendError(w, "Ошибка при получении списка задач: "+err.Error())
		return
	}

	sendJSONResponse(w, map[string][]db.Task{"tasks": tasks})
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var t db.Task

	if err := json.NewDecoder(r.Body).Decode(&t); err != nil {
		sendError(w, "Ошибка десериализации JSON")
		return
	}

	if t.Title == "" {
		sendError(w, "Не указан заголовок задачи")
		return
	}

	now := time.Now().Truncate(24 * time.Hour)
	todayStr := now.Format(nextdate.DateFormat)

	if t.Date == "" {
		t.Date = todayStr
	}

	parsedDate, err := time.Parse(nextdate.DateFormat, t.Date)
	if err != nil {
		sendError(w, "Дата представлена в неверном формате")
		return
	}

	if parsedDate.Before(now) {
		if t.Repeat == "" {
			t.Date = todayStr
		} else {
			next, err := nextdate.NextDate(time.Now(), t.Date, t.Repeat)
			if err != nil {
				sendError(w, err.Error())
				return
			}
			t.Date = next
		}
	} else {
		if t.Repeat != "" {
			_, err := nextdate.NextDate(parsedDate, t.Date, t.Repeat)
			if err != nil {
				sendError(w, err.Error())
				return
			}
		}
	}

	id, err := db.AddTask(DB, t)
	if err != nil {
		sendError(w, "Ошибка при добавлении в БД: "+err.Error())
		return
	}

	sendJSONResponse(w, map[string]string{"id": strconv.FormatInt(id, 10)})
}

func NextDateHandler(w http.ResponseWriter, r *http.Request) {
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
	id := r.FormValue("id")
	if id == "" {
		sendError(w, "Не указан идентификатор")
		return
	}

	task, err := db.GetTask(DB, id)
	if err != nil {
		sendError(w, "Задача не найдена")
		return
	}

	if task.Repeat == "" {
		err = db.DeleteTask(DB, id)
		if err != nil {
			sendError(w, err.Error())
			return
		}
	} else {
		next, err := nextdate.NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			sendError(w, "Ошибка расчета следующей даты: "+err.Error())
			return
		}
		err = db.UpdateTaskDate(DB, id, next)
		if err != nil {
			sendError(w, err.Error())
			return
		}
	}

	sendJSONResponse(w, map[string]any{})
}
