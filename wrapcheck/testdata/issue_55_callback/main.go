package main

import "encoding/json"

func withSpan(f func() ([]byte, error)) ([]byte, error) {
	return f()
}

func directReturn() ([]byte, error) {
	return withSpan(func() ([]byte, error) {
		return json.Marshal(struct{}{}) // want "error returned from external package is unwrapped"
	})
}

func assignedReturn() ([]byte, error) {
	return withSpan(func() ([]byte, error) {
		data, err := json.Marshal(struct{}{})
		return data, err // want "error returned from external package is unwrapped"
	})
}
