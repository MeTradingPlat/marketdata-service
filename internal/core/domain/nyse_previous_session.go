package domain

import "time"

func PreviousNYSESessionDay(dayET time.Time) time.Time {
	y, m, d := dayET.Date()
	day := time.Date(y, m, d, 0, 0, 0, 0, dayET.Location()).AddDate(0, 0, -1)
	for day.Weekday() == time.Saturday || day.Weekday() == time.Sunday || IsNYSEHoliday(day) {
		day = day.AddDate(0, 0, -1)
	}
	return day
}
