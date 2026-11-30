// Package b holds functions whose blocks go1.26.0 and go1.27.4 place apart.
package b

// Grade has 9 branches; its test runs the first if alone.
func Grade(n int) string {
	if n < 0 {
		return "negative"
	}
	switch {
	case n == 0:
		return "zero"
	case n < 10:
		return "small"
	case n < 100:
		return "medium"
	case n < 1000:
		return "large"
	}
	for i := 0; i < n%7; i++ {
		n -= i
	}
	if n%2 == 0 && n > 5000 {
		return "even"
	}
	return "huge"
}

// Sum has 5 branches, 2 of them in the literal it holds; no test runs it.
func Sum(xs []int) int {
	total := 0
	add := func(x int) {
		if x > 0 {
			total += x
		}
		if x > 100 {
			total++
		}
	}
	for _, x := range xs {
		add(x)
	}
	if total > 1000 {
		return 1000
	}
	return total
}

// Empty has a body with no statement.
func Empty() {}

// usage spans two lines, so that a copy with CRLF ends holds a carriage return inside it.
const usage = `grade: n
  n is a whole number`
