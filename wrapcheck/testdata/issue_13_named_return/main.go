package main

import (
	"encoding/json"
	"fmt"
	"strconv"
)

func main() {
	do()
}

func do() (err error) {
	err = json.Unmarshal([]byte(""), nil)
	return // want `error returned from external package is unwrapped`
}

func grouped() (first, second error) {
	first, second = fmt.Errorf("first"), json.Unmarshal(nil, nil)
	return // want `error returned from external package is unwrapped`
}

func nested() (outer error) {
	func() (inner error) {
		inner = json.Unmarshal(nil, nil)
		return // want `error returned from external package is unwrapped`
	}()
	return
}

func cleared() (err error) {
	err = json.Unmarshal(nil, nil)
	err = nil
	return
}

func wrappedOnExit() (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("decode: %w", err)
		}
	}()
	err = json.Unmarshal(nil, nil)
	return
}

func onBranch(try bool) (err error) {
	if try {
		err = json.Unmarshal(nil, nil)
		return // want `error returned from external package is unwrapped`
	}
	return
}

func inClosure() (err error) {
	_ = func() {
		err = json.Unmarshal(nil, nil)
	}
	return
}

func parse() (value int, err error) {
	value, err = strconv.Atoi("abc")
	return // want `error returned from external package is unwrapped`
}

func overwritten() (err error) {
	err, err = json.Unmarshal(nil, nil), nil
	return
}

func overwrittenWithCall() (err error) {
	err, err = nil, json.Unmarshal(nil, nil)
	return // want `error returned from external package is unwrapped`
}

func indirect() (err error) {
	p := &err
	err, *p = json.Unmarshal(nil, nil), nil
	return
}
