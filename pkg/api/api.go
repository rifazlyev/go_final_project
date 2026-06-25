package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/rifazlyev/go_final_project/pkg/auth"
	"github.com/rifazlyev/go_final_project/pkg/db"
)

const (
	ContentType     = "Content-Type"
	ApplicationJson = "application/json; charset=UTF-8"
	TaskLimit       = 50
)

var (
	ErrNoTitle       = errors.New("title is required")
	ErrIncorrectDate = errors.New("date format must be in format 'YYYYMMDD'")
	ErrTaskID        = errors.New("task id not specified")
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

	search := r.FormValue("search")

	var tasks []db.Task
	var err error

	switch {
	case search == "":
		tasks, err = db.GetTasks(TaskLimit)
	default:
		if date, perr := time.Parse("02.01.2006", search); perr == nil {
			tasks, err = db.SearchTaskByDate(date.Format(DateFormat), TaskLimit)
		} else {
			tasks, err = db.SearchTaskByText(search, TaskLimit)
		}
	}

	if err != nil {
		SendError(w, http.StatusInternalServerError, err.Error())
		return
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

func SignHandler(password string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Password string `json:"password"`
		}

		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			SendError(w, http.StatusBadRequest, err.Error())
			return
		}

		envPassword := password

		if req.Password != envPassword {
			SendError(w, http.StatusBadRequest, "wrong password")
			return
		}

		token, err := auth.GenerateToken([]byte(envPassword))
		if err != nil {
			SendError(w, http.StatusInternalServerError, err.Error())
			return
		}
		WriteJson(w, http.StatusOK, map[string]string{"token": token})

	}

}
