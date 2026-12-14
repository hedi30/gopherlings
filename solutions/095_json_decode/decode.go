// Going the other way: json.Unmarshal(data, &v) fills v from JSON.
//
//   - Pass a POINTER. Unmarshal(data, v) with a value has nowhere to write
//     (go vet catches this one).
//   - Keys match field names case-insensitively, so "name" fills Name for
//     free. A key like "download_count" needs a tag.
//   - Keys you have no field for are silently ignored. Missing keys leave the
//     zero value.
//
// Don't know the shape in advance? Decode into map[string]any. Then every
// JSON number arrives as float64 (JSON has no int type!), objects as
// map[string]any and arrays as []any. A type assertion to int never works.
//
// For streams - an HTTP body, a log file with one object after another - use
// a json.Decoder. Each Decode call reads the next value, and at the clean
// end of the input it returns io.EOF, which means "done", not "failed".
// dec.DisallowUnknownFields() makes unexpected keys an error, which is handy
// for catching typos in config files.
//
// Fix the three functions so decode_test.go passes.

package jsondecode

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Release is a (trimmed down) release as a code-hosting API returns it.
type Release struct {
	Tag    string  `json:"tag_name"`
	Draft  bool    `json:"draft"`
	Assets []Asset `json:"assets"`
}

// Asset is one downloadable file of a release.
type Asset struct {
	Name      string `json:"name"`
	Downloads int    `json:"download_count"`
}

// ParseRelease decodes one release.
func ParseRelease(data []byte) (Release, error) {
	var r Release
	err := json.Unmarshal(data, &r)
	return r, err
}

// StarCount reads "stargazers_count" from a repository JSON object without
// declaring a struct for it.
func StarCount(data []byte) (int, error) {
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return 0, err
	}
	stars, ok := m["stargazers_count"].(float64)
	if !ok {
		return 0, fmt.Errorf("stargazers_count is missing or not a number")
	}
	return int(stars), nil
}

// Event is one entry of a payment log.
type Event struct {
	User   string `json:"user"`
	Amount int    `json:"amount"`
}

// SumAmounts reads a stream of Event objects and adds up their amounts.
// An object with an unknown key is an error.
func SumAmounts(r io.Reader) (int, error) {
	dec := json.NewDecoder(r)
	dec.DisallowUnknownFields()
	total := 0
	for {
		var e Event
		err := dec.Decode(&e)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return 0, err
		}
		total += e.Amount
	}
	return total, nil
}
