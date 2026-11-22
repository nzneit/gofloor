package bodyclose

import "net/http"

// Status sends req and returns the response's status code.
func Status(c *http.Client, req *http.Request) (int, error) {
	resp, err := c.Do(req)
	if err != nil {
		return 0, err
	}
	return resp.StatusCode, nil
}
