// encoding/json turns structs into JSON with json.Marshal. You steer it with
// struct tags - string literals after the field type (like serde attributes):
//
//	type T struct {
//		A string `json:"a"`            // the key is "a" instead of "A"
//		B int    `json:"b,omitempty"`  // left out when zero ("", 0, nil, empty slice)
//		C string `json:"-"`            // never marshaled
//		d int                          // unexported: json cannot even see it!
//	}
//
// Tag syntax is strict: key:"value", no space after the colon. A typo there
// is silently ignored at runtime... luckily `go vet` checks struct tags.
//
// Gotcha: a nil slice marshals as null, not []. With omitempty, an empty or
// nil slice disappears from the output instead.
//
// Our API documents a User like this:
//   - keys are lower case: id, name, email, tags, is_admin, age
//   - email and tags are omitted when empty
//   - the password hash is never sent to clients!
//
// Fix the struct so the program prints exactly what the API promises.

package main

import (
	"encoding/json"
	"fmt"
)

// User is an account as the API returns it.
type User struct {
	ID       int      `json:"id"`
	Name     string   `json:"name"`
	Email    string   `json:"email,omitempty"`
	Password string   `json:"-"`
	Tags     []string `json:"tags,omitempty"`
	Admin    bool     `json:"is_admin"`
	Age      int      `json:"age"`
}

func main() {
	users := []User{
		{ID: 1, Name: "Ada", Email: "ada@example.com", Password: "s3cr3t-hash",
			Tags: []string{"math", "engines"}, Admin: true, Age: 36},
		{ID: 2, Name: "Rob", Password: "hunter2-hash", Age: 40},
	}
	for _, u := range users {
		data, err := json.Marshal(u)
		if err != nil {
			fmt.Println("marshal failed:", err)
			return
		}
		fmt.Println(string(data))
	}
}
