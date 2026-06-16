package api

import (
	"errors"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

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

	timeStart, err := time.Parse(dateFormat, dstart)

	if err != nil {
		return "", err
	}

	dataSlice := strings.Split(repeat, " ")

	switch dataSlice[0] {
	case "y":
		for {
			timeStart = timeStart.AddDate(1, 0, 0)
			if afterNow(timeStart, now) {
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
			if afterNow(timeStart, now) {
				break
			}
		}

	default:
		return "", errIncorrectRepeat
	}

	return timeStart.Format(dateFormat), nil
}

func afterNow(date time.Time, now time.Time) bool {
	return date.After(now)
}
