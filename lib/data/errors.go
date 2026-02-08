package data

import "errors"

var (
	ErrRecordExists = errors.New("Record hash exists in current collection")
)
