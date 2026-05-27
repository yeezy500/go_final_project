package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func afterNow(date, now time.Time) bool {
	dy, dm, dd := date.Date()
	ny, nm, nd := now.Date()
	if dy != ny {
		return dy > ny
	}
	if dm != nm {
		return dm > nm
	}
	return dd > nd
}

// правило повторения
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", err
	}

	repeat = strings.TrimSpace(repeat)
	if repeat == "" {
		return "", errors.New("пустое правило повторения")
	}

	parts := strings.Split(repeat, " ")
	switch parts[0] {
	case "y":
		if len(parts) != 1 {
			return "", errors.New("некорректное правило y")
		}
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
	case "d":
		if len(parts) != 2 {
			return "", errors.New("некорректное правило d")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days < 1 || days > 400 {
			return "", errors.New("некорректный интервал дней")
		}
		for {
			date = date.AddDate(0, 0, days)
			if afterNow(date, now) {
				break
			}
		}
	default:
		return "", errors.New("неизвестное правило повторения")
	}

	return date.Format(DateFormat), nil
}

// обработчик для расчета следующей даты
func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.Parse(DateFormat, nowStr)
		if err != nil {
			writeError(w, "некорректная дата now")
			return
		}
	}

	next, err := NextDate(now, dateStr, repeat)
	if err != nil {
		writeError(w, err.Error())
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(next))
}

// выведение ошибок
func writeError(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	http.Error(w, msg, http.StatusBadRequest)
}
