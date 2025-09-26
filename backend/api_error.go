package main

import "fmt"

type KV struct {
	k string
	v any
}

type ApiError struct {
	detailsPublic bool
	status        int
	message       string
	details       KV
	cause         error
}

func (e ApiError) Error() string {
	msg := fmt.Sprintf("api_error: %s status:%d", e.message, e.status)
	if e.detailsPublic && len(e.details) > 0 {
		return fmt.Sprintf("%s details", msg)
	}
	return fmt.Sprintf(msg)
}
