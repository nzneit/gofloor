// Package x holds a function its test calls and one that nothing calls.
package x

// Live is called by the test.
func Live() {}

// Dead is called by nothing.
func Dead() {}
