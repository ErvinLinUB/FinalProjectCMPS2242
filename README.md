# Belize Holidays API

Completion date: May 3rd, 2026

*- Ervin Lin*

---

# Curl Commands Test:
Run server:
```
go run .
```

Open frontend by heading over to:
```
http://localhost:4000/
```

Curl commands:
```
# Health check
curl -i localhost:4000/v1/health

# All holidays for 2026
curl -i localhost:4000/v1/holidays/year/2026

# Holidays this month
curl -i localhost:4000/v1/holidays/current-month

# Holidays next month
curl -i localhost:4000/v1/holidays/next-month

# Next upcoming holiday
curl -i localhost:4000/v1/holidays/next

# Is today a holiday?
curl -i localhost:4000/v1/holidays/today

# All occasions
curl -i localhost:4000/v1/holidays/occasions

# All dates
curl -i localhost:4000/v1/holidays/dates

# All days
curl -i localhost:4000/v1/holidays/days

# Try an unsupported year
curl -i localhost:4000/v1/holidays/year/2025
```