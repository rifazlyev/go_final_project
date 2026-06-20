package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/rifazlyev/go_final_project/pkg/db"
)

const (
	ContentType     = "Content-Type"
	ApplicationJson = "application/json; charset=UTF-8"
)

var (
	NoTitleError  = errors.New("title is required")
	IncorrectDate = errors.New("date format must be in format 'YYYYMMDD'")
	TaskIdErr     = errors.New("task id not specified")
)

type TaskList struct {
	Tasks []db.Task `json:"tasks"`
}

func NextDayHandler(w http.ResponseWriter, r *http.Request) {
	now := r.FormValue("now")
	nowDate, err := time.Parse(DateFormat, now)
	if err != nil {
		nowDate = time.Now()
	}
	dstart := r.FormValue("date")
	repeat := r.FormValue("repeat")
	res, err := NextDate(nowDate, dstart, repeat)

	if err != nil {
		SendError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err = w.Write([]byte(res)); err != nil {
		log.Println(err)
	}
}

func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	task, err := getTaskFromResponse(r)
	if err != nil {
		SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		SendError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var responseDate = map[string]string{"id": strconv.FormatInt(id, 10)}
	WriteJson(w, http.StatusCreated, responseDate)
}

func GetTasksHandler(w http.ResponseWriter, r *http.Request) {
	limit := 50
	var tasks []db.Task
	query := r.FormValue("search")
	var isDate bool

	date, err := time.Parse("02.01.2006", query)
	if err == nil {
		isDate = true
		query = date.Format(DateFormat)
	}

	switch isDate {
	case true:
		tasks, err = db.SearchTaskByDate(query, limit)
		if err != nil {
			SendError(w, http.StatusInternalServerError, err.Error())
			return
		}

	default:
		if query == "" {
			tasks, err = db.GetTasks(limit)
			if err != nil {
				SendError(w, http.StatusInternalServerError, err.Error())
				return
			}
		} else {
			tasks, err = db.SearchTaskByText(query, limit)
			if err != nil {
				SendError(w, http.StatusInternalServerError, err.Error())
				return
			}
		}
	}
	res := TaskList{Tasks: tasks}
	WriteJson(w, http.StatusOK, res)
}

func GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	id, err := GetIdFromQuery(r)
	if err != nil {
		SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		HandleDbError(w, err)
		return
	}
	WriteJson(w, http.StatusOK, task)
}

func DoneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id, err := GetIdFromQuery(r)
	if err != nil {
		SendError(w, http.StatusBadRequest, err.Error())
		return
	}
	task, err := db.GetTask(id)
	if err != nil {
		HandleDbError(w, err)
		return
	}

	if task.Repeat == "" {
		if err = db.DeleteTask(id); err != nil {
			HandleDbError(w, err)
			return
		}

		SendEmptyResponse(w)
		return
	}

	nextDate, err := NextDate(time.Now(), task.Date, task.Repeat)
	if err != nil {
		SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = db.UpdateDateTask(nextDate, task.Id)
	if err != nil {
		HandleDbError(w, err)
		return
	}

	SendEmptyResponse(w)
}

func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	task, err := getTaskFromResponse(r)
	if err != nil {
		SendError(w, http.StatusBadRequest, err.Error())
		return
	}
	err = db.UpdateTask(&task)
	if err != nil {
		HandleDbError(w, err)
		return
	}

	SendEmptyResponse(w)
}

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id, err := GetIdFromQuery(r)
	if err != nil {
		SendError(w, http.StatusBadRequest, err.Error())
		return
	}

	err = db.DeleteTask(id)

	if err != nil {
		HandleDbError(w, err)
		return
	}

	SendEmptyResponse(w)
}
