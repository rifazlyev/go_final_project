package db

import (
	"database/sql"
	"errors"
)

const taskColumns = "id, date, title, comment, repeat"

var ErrTaskNotFound = errors.New("task not found")

type Task struct {
	Id      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	var id int64
	query := `INSERT INTO scheduler(date, title, comment, repeat) VALUES (:date, :title, :comment, :repeat)`
	res, err := DB.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
	)

	if err == nil {
		id, err = res.LastInsertId()
	}

	return id, err
}

func queryTasks(query string, limit int, args ...any) ([]Task, error) {
	res, err := DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer res.Close()
	return getTasksFromDB(res, limit)
}

func GetTasks(limit int) ([]Task, error) {
	query := "SELECT " + taskColumns + " FROM scheduler ORDER BY date LIMIT :limit"
	argLimit := sql.Named("limit", limit)
	return queryTasks(query, limit, argLimit)
}

func SearchTaskByText(text string, limit int) ([]Task, error) {
	text = "%" + text + "%"
	argText := sql.Named("text", text)
	argLimit := sql.Named("limit", limit)
	query := "SELECT " + taskColumns + " FROM scheduler WHERE title LIKE :text OR comment LIKE :text ORDER BY date LIMIT :limit"
	return queryTasks(query, limit, argText, argLimit)

}

func SearchTaskByDate(date string, limit int) ([]Task, error) {
	query := "SELECT " + taskColumns + " FROM scheduler WHERE date = :date ORDER BY date LIMIT :limit"
	argDate := sql.Named("date", date)
	argLimit := sql.Named("limit", limit)
	return queryTasks(query, limit, argDate, argLimit)
}

func getTasksFromDB(rows *sql.Rows, limit int) ([]Task, error) {
	tasks := make([]Task, 0, limit)
	for rows.Next() {
		var t Task
		err := rows.Scan(&t.Id, &t.Date, &t.Title, &t.Comment, &t.Repeat)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func GetTask(id int) (Task, error) {
	var task Task
	query := "SELECT " + taskColumns + " FROM scheduler WHERE id = :id"
	res := DB.QueryRow(query, sql.Named("id", id))
	err := res.Scan(&task.Id, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrTaskNotFound
	}

	return task, err
}

func UpdateTask(task *Task) error {
	query := `UPDATE scheduler SET date = :date, title = :title, comment = :comment, repeat = :repeat WHERE id = :id`

	result, err := DB.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
		sql.Named("id", task.Id),
	)

	if err == nil {
		err = rowsAffectedError(result)
	}

	return err
}

func UpdateDateTask(nextDate string, id string) error {
	query := `UPDATE scheduler SET date = :nextDate WHERE id = :id`

	result, err := DB.Exec(query,
		sql.Named("nextDate", nextDate),
		sql.Named("id", id),
	)

	if err == nil {
		err = rowsAffectedError(result)
	}

	return err
}

func DeleteTask(id int) error {
	query := `DELETE FROM scheduler WHERE id = :id`

	result, err := DB.Exec(query, sql.Named("id", id))

	if err == nil {
		err = rowsAffectedError(result)
	}

	return err
}

func rowsAffectedError(result sql.Result) error {
	affectedRow, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affectedRow == 0 {
		return ErrTaskNotFound
	}

	return nil
}
