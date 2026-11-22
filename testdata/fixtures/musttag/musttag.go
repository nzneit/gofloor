package musttag

import "encoding/json"

// User is a user of the service.
type User struct {
	ID    int
	Email string
}

// Encode returns u as JSON.
func Encode(u User) ([]byte, error) {
	return json.Marshal(u)
}
