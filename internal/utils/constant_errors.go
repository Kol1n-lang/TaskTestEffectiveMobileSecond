package utils

import "errors"

var (
	ErrInvalidStartDate = errors.New("invalid start_date format, expected MM-YYYY")
	ErrInvalidEndDate   = errors.New("invalid end_date format, expected MM-YYYY")
)
