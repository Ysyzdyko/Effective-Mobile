package domain

import "errors"

var (
	ErrInvalidServiceName = errors.New("invalid service name")
	ErrInvalidPrice       = errors.New("price must be non-negative")
	ErrInvalidUserID      = errors.New("invalid user ID")
	ErrInvalidDateRange   = errors.New("end date cannot be before start date")
	ErrInvalidDateFormat  = errors.New("invalid date format, expected MM-YYYY")

	ErrSubscriptionNotFound = errors.New("subscription not found")

	ErrDatabaseConnection = errors.New("database connection failed")
	ErrQueryExecution     = errors.New("query execution failed")
)
