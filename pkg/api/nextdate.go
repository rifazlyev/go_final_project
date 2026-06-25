package api

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/rifazlyev/go_final_project/pkg/db"
)

const DateFormat = "20060102"

var (
	errEmptyRepeat     = errors.New("empty repeat rule")
	errIncorrectRepeat = errors.New("incorrect repeat format")
	errRangeRepeat     = errors.New("repeat value can be from 1 to 400")
	errNotRange        = errors.New("interval is not specified")
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errEmptyRepeat
	}

	timeStart, err := time.Parse(DateFormat, dstart)

	if err != nil {
		return "", err
	}

	dataSlice := strings.Split(repeat, " ")

	switch dataSlice[0] {
	case "y":
		for {
			timeStart = timeStart.AddDate(1, 0, 0)
			if timeStart.After(now) {
				break
			}
		}

	case "d":
		if len(dataSlice) != 2 {
			return "", errNotRange
		}
		interval, err := strconv.Atoi(dataSlice[1])
		if err != nil {
			return "", err
		}

		if interval < 1 || interval > 400 {
			return "", errRangeRepeat
		}

		for {
			timeStart = timeStart.AddDate(0, 0, interval)
			if timeStart.After(now) {
				break
			}
		}

	default:
		return "", errIncorrectRepeat
	}

	return timeStart.Format(DateFormat), nil
}

func CheckDate(task *db.Task) error {
	n := time.Now()
	now := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, n.Location())
	var t time.Time
	var err error
	var next string

	switch task.Date {
	case "":
		task.Date = now.Format(DateFormat)
		t = now
	default:
		t, err = time.Parse(DateFormat, task.Date)
		if err != nil {
			return ErrIncorrectDate
		}
	}

	if task.Repeat != "" {
		if next, err = NextDate(now, task.Date, task.Repeat); err != nil {
			return err
		}
	}

	if now.After(t) {
		if task.Repeat == "" {
			task.Date = now.Format(DateFormat)
		} else {
			task.Date = next
		}
	}
	return nil
}
