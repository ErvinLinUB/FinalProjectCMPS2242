package main

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"
)

// holidaysThisMonth returns all holidays in the current calendar month.
func (app *application) holidaysThisMonth(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	query := `SELECT id, year, month, day, date, occasion FROM holidays WHERE month = $1 ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query, int(now.Month()))
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var holidays []Holiday
	for rows.Next() {
		var h Holiday
		err := rows.Scan(&h.ID, &h.Year, &h.Month, &h.Day, &h.Date, &h.Occasion)
		if err != nil {
			app.serverError(w, err)
			return
		}
		holidays = append(holidays, h)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{
		"month":    now.Month().String(),
		"holidays": holidays,
	}, nil)
}

// listOccasions returns only the occasion names for all holidays in 2026.
func (app *application) listOccasions(w http.ResponseWriter, r *http.Request) {
	query := `SELECT occasion FROM holidays WHERE year = 2026 ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var occasions []string
	for rows.Next() {
		var o string
		err := rows.Scan(&o)
		if err != nil {
			app.serverError(w, err)
			return
		}
		occasions = append(occasions, o)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"occasions": occasions}, nil)
}

// listDates returns only the date strings for all holidays in 2026.
func (app *application) listDates(w http.ResponseWriter, r *http.Request) {
	query := `SELECT date FROM holidays WHERE year = 2026 ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var dates []string
	for rows.Next() {
		var d string
		err := rows.Scan(&d)
		if err != nil {
			app.serverError(w, err)
			return
		}
		dates = append(dates, d)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"dates": dates}, nil)
}

// listDays returns only the day names for all holidays in 2026.
func (app *application) listDays(w http.ResponseWriter, r *http.Request) {
	query := `SELECT day FROM holidays WHERE year = 2026 ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var days []string
	for rows.Next() {
		var d string
		err := rows.Scan(&d)
		if err != nil {
			app.serverError(w, err)
			return
		}
		days = append(days, d)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"days": days}, nil)
}

// isHolidayToday checks if today is a holiday and returns a message accordingly.
func (app *application) isHolidayToday(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	month := int(now.Month())
	day := now.Day()

	// Build the date string in the same format as the database e.g. "1st January".
	dateSuffix := daySuffix(day)
	dateStr := fmt.Sprintf("%d%s %s", day, dateSuffix, now.Month().String())

	query := `SELECT occasion FROM holidays WHERE month = $1 AND date = $2`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var occasion string
	err := app.db.QueryRowContext(ctx, query, month, dateStr).Scan(&occasion)
	if err != nil {
		// No matching holiday found — today is not a holiday.
		app.writeJSON(w, http.StatusOK, envelope{
			"is_holiday": false,
			"date":       dateStr,
			"message":    "The next holiday is soon here. Hold on a bit longer!",
		}, nil)
		return
	}

	// A holiday was found — today is a holiday.
	app.writeJSON(w, http.StatusOK, envelope{
		"is_holiday": true,
		"date":       dateStr,
		"occasion":   occasion,
		"message":    "Congratulations! Today is a holiday!",
	}, nil)
}

// nextHoliday returns the next upcoming holiday after today.
func (app *application) nextHoliday(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	month := int(now.Month())
	day := now.Day()

	// Extract the numeric part of the date string by removing the ordinal suffix
	// then compare it as an integer against today's day number.
	query := `
		SELECT id, year, month, day, date, occasion
		FROM holidays
		WHERE year = 2026 AND (
			month > $1
			OR (month = $1 AND CAST(REGEXP_REPLACE(SPLIT_PART(date, ' ', 1), '[^0-9]', '', 'g') AS INTEGER) > $2)
		)
		ORDER BY month, CAST(REGEXP_REPLACE(SPLIT_PART(date, ' ', 1), '[^0-9]', '', 'g') AS INTEGER)
		LIMIT 1`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var h Holiday
	err := app.db.QueryRowContext(ctx, query, month, day).Scan(
		&h.ID, &h.Year, &h.Month, &h.Day, &h.Date, &h.Occasion,
	)
	if err != nil {
		app.writeJSON(w, http.StatusOK, envelope{
			"message": "No more holidays remaining for 2026.",
		}, nil)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{"next_holiday": h}, nil)
}

// holidaysNextMonth returns all holidays in the month after the current one.
func (app *application) holidaysNextMonth(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	// Add one month to get next month's number.
	nextMonth := int(now.Month()) + 1
	nextMonthName := time.Month(nextMonth).String()

	// If we are in December, wrap to January.
	if nextMonth > 12 {
		nextMonth = 1
		nextMonthName = "January"
	}

	query := `SELECT id, year, month, day, date, occasion FROM holidays WHERE month = $1 ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query, nextMonth)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var holidays []Holiday
	for rows.Next() {
		var h Holiday
		err := rows.Scan(&h.ID, &h.Year, &h.Month, &h.Day, &h.Date, &h.Occasion)
		if err != nil {
			app.serverError(w, err)
			return
		}
		holidays = append(holidays, h)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{
		"month":    nextMonthName,
		"holidays": holidays,
	}, nil)
}

// holidaysByYear returns all holidays for a given year. Only 2026 is supported.
func (app *application) holidaysByYear(w http.ResponseWriter, r *http.Request) {
	year, err := strconv.Atoi(r.PathValue("year"))
	if err != nil || year < 1 {
		app.badRequest(w, "invalid year")
		return
	}

	// Only 2026 is in the database.
	if year != 2026 {
		app.writeJSON(w, http.StatusOK, envelope{
			"error": "only 2026 holidays are available in this database",
		}, nil)
		return
	}

	query := `SELECT id, year, month, day, date, occasion FROM holidays WHERE year = $1 ORDER BY id`

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	rows, err := app.db.QueryContext(ctx, query, year)
	if err != nil {
		app.serverError(w, err)
		return
	}
	defer rows.Close()

	var holidays []Holiday
	for rows.Next() {
		var h Holiday
		err := rows.Scan(&h.ID, &h.Year, &h.Month, &h.Day, &h.Date, &h.Occasion)
		if err != nil {
			app.serverError(w, err)
			return
		}
		holidays = append(holidays, h)
	}
	if err = rows.Err(); err != nil {
		app.serverError(w, err)
		return
	}

	app.writeJSON(w, http.StatusOK, envelope{
		"year":     year,
		"holidays": holidays,
	}, nil)
}

// daySuffix returns the ordinal suffix for a day number e.g. 1 -> "st", 2 -> "nd".
func daySuffix(day int) string {
	switch day {
	case 1, 21, 31:
		return "st"
	case 2, 22:
		return "nd"
	case 3, 23:
		return "rd"
	default:
		return "th"
	}
}
