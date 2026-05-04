package main

import "net/http"

// serve registers all API routes and starts the HTTP server on port 4000.
func serve(app *application) error {
	mux := http.NewServeMux()

	// Returns all holidays for the current month.
	mux.HandleFunc("GET /v1/holidays/current-month", app.holidaysThisMonth)

	// Returns all occasions for 2026.
	mux.HandleFunc("GET /v1/holidays/occasions", app.listOccasions)

	// Returns all dates for 2026.
	mux.HandleFunc("GET /v1/holidays/dates", app.listDates)

	// Returns all days for 2026.
	mux.HandleFunc("GET /v1/holidays/days", app.listDays)

	// Returns whether today is a holiday and what holiday it is.
	mux.HandleFunc("GET /v1/holidays/today", app.isHolidayToday)

	// Returns the next upcoming holiday from today.
	mux.HandleFunc("GET /v1/holidays/next", app.nextHoliday)

	// Returns all holidays for next month.
	mux.HandleFunc("GET /v1/holidays/next-month", app.holidaysNextMonth)

	// Returns all holidays for a specific year (only 2026 supported).
	mux.HandleFunc("GET /v1/holidays/year/{year}", app.holidaysByYear)

	// Health check route.
	mux.HandleFunc("GET /v1/health", app.health)

	// Static file server
	fileServer := http.FileServer(http.Dir("./frontend"))
	mux.Handle("GET /", fileServer)

	return http.ListenAndServe(":4000", mux)
}
