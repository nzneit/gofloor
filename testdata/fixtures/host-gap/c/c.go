// Package c builds only where a file of its own defines pageSize.
package c

// Size returns the page size of the system.
func Size() int { return pageSize() }
