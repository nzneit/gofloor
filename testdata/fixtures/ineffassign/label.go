package label

import "fmt"

// Format names the item with the given id.
var Format = func(id int) string {
	name := "item"
	name = fmt.Sprintf("item-%d", id)
	return name
}
