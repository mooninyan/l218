package main

import "errors"

// ErrNotFound error for 404 http status
var ErrNotFound = errors.New("event not found")
