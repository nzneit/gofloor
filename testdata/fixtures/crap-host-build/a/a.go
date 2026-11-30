// Package a builds only where a file of its own defines pageSize.
package a

// Size returns the page size of the system.
func Size() int { return pageSize() }
