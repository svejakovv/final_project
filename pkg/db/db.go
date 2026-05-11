package db

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

type Task struct {
	ID      string `json:"id" db:"id"`
	Date    string `json:"date" db:"date"`
	Title   string `json:"title" db:"title"`
	Comment string `json:"comment" db:"comment"`
	Repeat  string `json:"repeat" db:"repeat"`
}

const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(255) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);
CREATE INDEX IF NOT EXISTS idx_date ON scheduler (date);
`

func Init(dbFile string) (*sqlx.DB, error) {
	_, err := os.Stat(dbFile)
	var install bool
	if err != nil {
		install = true
	}

	db, err := sqlx.Connect("sqlite", dbFile)
	if err != nil {
		return nil, err
	}

	if install {
		_, err = db.Exec(schema)
		if err != nil {
			db.Close()
			return nil, err
		}
	}

	return db, nil
}

func AddTask(db *sqlx.DB, t Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) 
              VALUES (:date, :title, :comment, :repeat)`
	res, err := db.NamedExec(query, t)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func GetTask(db *sqlx.DB, id string) (Task, error) {
	var t Task
	err := db.QueryRowx(`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`, id).StructScan(&t)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Task{}, fmt.Errorf("задача не найдена")
		}
		return Task{}, err
	}
	return t, nil
}

func UpdateTask(db *sqlx.DB, t Task) error {
	res, err := db.NamedExec(`UPDATE scheduler SET date=:date, title=:title, comment=:comment, repeat=:repeat WHERE id=:id`, t)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}
	return nil
}

func GetTasks(db *sqlx.DB, limit int, search string) ([]Task, error) {
	var tasks []Task
	var err error
	if search == "" {
		err = db.Select(&tasks, `SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?`, limit)
	} else {
		searchParam := "%" + search + "%"
		err = db.Select(&tasks, `SELECT id, date, title, comment, repeat FROM scheduler WHERE title LIKE ? OR comment LIKE ? ORDER BY date LIMIT ?`, searchParam, searchParam, limit)
	}
	if tasks == nil {
		tasks = []Task{}
	}
	return tasks, err
}

func DeleteTask(db *sqlx.DB, id string) error {
	res, err := db.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}
	return nil
}

func UpdateTaskDate(db *sqlx.DB, id string, nextDate string) error {
	res, err := db.Exec(`UPDATE scheduler SET date = ? WHERE id = ?`, nextDate, id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("задача не найдена")
	}
	return nil
}
