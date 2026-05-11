package nextdate

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

const DateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", errors.New("repeat rule is empty")
	}

	start, err := time.Parse(DateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("invalid start date: %v", err)
	}

	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)

	parts := strings.Split(repeat, " ")
	ruleType := parts[0]

	switch ruleType {
	case "y":
		res := start
		for {
			res = res.AddDate(1, 0, 0)
			if res.After(now) {
				return res.Format(DateFormat), nil
			}
		}

	case "d":
		if len(parts) < 2 {
			return "", errors.New("interval for 'd' not specified")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days > 400 || days < 1 {
			return "", errors.New("invalid interval for 'd' (max 400)")
		}

		res := start
		for {
			res = res.AddDate(0, 0, days)
			if res.After(now) {
				return res.Format(DateFormat), nil
			}
		}

	case "w":
		if len(parts) < 2 {
			return "", errors.New("days of week not specified")
		}
		weekDays, err := parseCSV(parts[1], 1, 7)
		if err != nil {
			return "", err
		}

		res := start
		for {
			res = res.AddDate(0, 0, 1)
			wd := int(res.Weekday())
			if wd == 0 {
				wd = 7
			}

			if contains(weekDays, wd) && res.After(now) {
				return res.Format(DateFormat), nil
			}
		}

	case "m":
		if len(parts) < 2 {
			return "", errors.New("days of month not specified")
		}
		days, err := parseCSV(parts[1], -2, 31)
		if err != nil {
			return "", err
		}
		var months []int
		if len(parts) > 2 {
			months, err = parseCSV(parts[2], 1, 12)
			if err != nil {
				return "", err
			}
		}

		res := start
		for {
			res = res.AddDate(0, 0, 1)

			if len(months) > 0 && !contains(months, int(res.Month())) {
				continue
			}

			dayMatch := false
			lastDay := lastDayOfMonth(res)
			for _, d := range days {
				actualDay := d
				if d < 0 {
					actualDay = lastDay + d + 1
				}
				if res.Day() == actualDay {
					dayMatch = true
					break
				}
			}

			if dayMatch && res.After(now) {
				return res.Format(DateFormat), nil
			}

			if res.Year() > now.Year()+10 {
				return "", errors.New("could not find next date within 10 years")
			}
		}

	default:
		return "", fmt.Errorf("unsupported repeat format: %s", ruleType)
	}
}

func parseCSV(s string, min, max int) ([]int, error) {
	parts := strings.Split(s, ",")
	var res []int
	for _, p := range parts {
		v, err := strconv.Atoi(p)
		if err != nil || v < min || v > max || v == 0 {
			return nil, fmt.Errorf("invalid value in rule: %s", p)
		}
		res = append(res, v)
	}
	sort.Ints(res)
	return res, nil
}

func contains(slice []int, val int) bool {
	for _, item := range slice {
		if item == val {
			return true
		}
	}
	return false
}

func lastDayOfMonth(t time.Time) int {
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.Local).Day()
}
