package db

import (
	"database/sql"
	"errors"
)

var TaskNotFoundErr = errors.New("task not found")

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

func GetTasks(limit int) ([]Task, error) {
	query := `SELECT * FROM scheduler ORDER BY date LIMIT :limit`
	res, err := DB.Query(query, sql.Named("limit", limit))
	if err != nil {
		return nil, err
	}
	defer res.Close()

	tasks, err := getTasksFromDB(res, limit)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func SearchTaskByText(text string, limit int) ([]Task, error) {
	text = "%" + text + "%"
	query := `SELECT * FROM scheduler WHERE title LIKE :text OR comment LIKE :text ORDER BY date LIMIT :limit`
	res, err := DB.Query(query,
		sql.Named("text", text),
		sql.Named("limit", limit),
	)

	if err != nil {
		return nil, err
	}
	defer res.Close()

	tasks, err := getTasksFromDB(res, limit)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}

func SearchTaskByDate(date string, limit int) ([]Task, error) {
	query := `SELECT * FROM scheduler WHERE date = :date ORDER BY date LIMIT :limit`
	res, err := DB.Query(query,
		sql.Named("date", date),
		sql.Named("limit", limit),
	)

	if err != nil {
		return nil, err
	}
	defer res.Close()

	tasks, err := getTasksFromDB(res, limit)
	if err != nil {
		return nil, err
	}

	return tasks, nil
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
	return tasks, nil
}

func GetTask(id int) (Task, error) {
	var task Task
	query := `SELECT * FROM scheduler WHERE id = :id`
	res := DB.QueryRow(query, sql.Named("id", id))
	err := res.Scan(&task.Id, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if errors.Is(err, sql.ErrNoRows) {
		err = TaskNotFoundErr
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

	if affectedRow == 0 {
		err = TaskNotFoundErr
	}

	return err
}
