# The ledger

This file is generated from the ledger that gofloor ships with; the command that writes it again is
go test ./internal/ledger -run TestTheDocumentMatchesTheLedger -update. A repository's time is the
sum of the medians of its modules, because gofloor checks a repository's modules one after another.

## Supported Go releases

- 1.26
- 1.27

## Tools

- golangci-lint v2.15.0, built from github.com/golangci/golangci-lint/v2/cmd/golangci-lint with go1.26.0
- govulncheck v1.10.0, built from golang.org/x/vuln/cmd/govulncheck with go1.26.0

## Programs

- deadexport, gofloor's own program, built from its embedded source on golang.org/x/tools v0.53.0 with go1.26.0

## tidy

| Rule | Tool | Defect class | Why | Fix | Time on rollproof (ms) | Time on github/gh-actions-lock (ms) | Date |
| --- | --- | --- | --- | --- | --- | --- | --- |
| tidy | go | go.mod or go.sum does not match the code | a module file that differs from the code builds differently on another machine. | go tool floor fix | 0 | 0 | 2026-11-27 |

## compromised

| Rule | Tool | Defect class | Why | Fix | Time on rollproof (ms) | Time on github/gh-actions-lock (ms) | Date |
| --- | --- | --- | --- | --- | --- | --- | --- |
| compromised | gofloor | a dependency is a module reported as malicious | a malicious module's code runs with the rights of whoever tests or runs this code, and it was written to do harm. | - | 200 | 200 | 2026-11-27 |

## build

| Rule | Tool | Defect class | Why | Fix | Time on rollproof (ms) | Time on github/gh-actions-lock (ms) | Date |
| --- | --- | --- | --- | --- | --- | --- | --- |
| build | go | the code does not compile or does not pass go vet | code that does not compile cannot ship, and vet's findings are mistakes that compile. | - | 7000 | 200 | 2026-11-27 |

## lint

| Rule | Tool | Defect class | Why | Fix | Findings on rollproof | Findings on github/gh-actions-lock | Read sample on rollproof | Read sample on github/gh-actions-lock | Date |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| errcheck | golangci-lint | an error result is dropped | a dropped error hides a failed write or close. | handle the error, or suppress with //nolint:errcheck // \<reason\> | 189 | 59 | 10/0 | 10/10 | 2026-11-27 |
| gofumpt | golangci-lint | a file is not formatted the way gofumpt formats it | one format keeps diffs small and reviews about content. | go tool floor fix | 107 | 12 | 10/10 | 10/10 | 2026-11-27 |
| modernize | golangci-lint | code uses an older form where the module's Go version has a simpler one | the older form is longer and easier to get wrong, such as a hand-written search loop. | rewrite the code in the form the message names, such as slices.Contains | 114 | 61 | 10/10 | 10/10 | 2026-11-27 |
| noctx | golangci-lint | an HTTP request, a dial, a lookup or a command is started without a context | it cannot be cancelled and has no deadline, so it can hang without end. | use the function that the message names and pass it the caller's context.Context | 69 | 13 | 10/10 | 10/10 | 2026-11-27 |
| thelper | golangci-lint | a test helper does not call t.Helper() first, or does not take \*testing.T first as t | a failure is then reported at the helper's line, not at the test that called it. | make t.Helper() the first line of the helper, and pass the \*testing.T first, named t | 123 | 28 | 10/10 | 10/10 | 2026-11-27 |
| forcetypeassert | golangci-lint | a type assertion has no ", ok" check | a value of another type makes the program panic at run time. | write v, ok := x.(T) and handle the case where ok is false | 41 | 61 | 10/10 | 10/10 | 2026-11-27 |
| predeclared | golangci-lint | a variable, parameter or type takes the name of a built-in such as new, len or max | the built-in cannot be used in that scope, and the reader can mistake one for the other. | rename it, for example new to newValue | 19 | 18 | 10/10 | 10/10 | 2026-11-27 |
| unparam | golangci-lint | an unexported function has a parameter or a result that does nothing | callers pass or check values that change nothing, which hides dead code or a bug. | remove the parameter or result and update the callers, or use the parameter | 16 | 12 | 10/7 | 10/10 | 2026-11-27 |
| staticcheck | golangci-lint | code that staticcheck marks as a bug, a misuse of the standard library or a needless form | such code does not do what it seems to do, such as a call whose result is thrown away. | change the code as the message says, or suppress with //nolint:staticcheck // \<reason\> | 10 | 13 | 10/10 | 10/10 | 2026-11-27 |
| errorlint | golangci-lint | an error is formatted with %v, or compared with == or a type assertion, instead of being wrapped or matched | errors.Is and errors.As cannot see a cause that %v flattened, and == fails on a wrapped error. | format the error with %w; compare with errors.Is and convert with errors.As | 27 | 4 | 10/10 | 4/4 | 2026-11-27 |
| musttag | golangci-lint | a struct that is encoded or decoded as JSON or XML has exported fields without tags | the wire names then follow the Go field names, so renaming a field silently changes the format. | add a json:"\<name\>" tag (or xml:"\<name\>") to every exported field of the struct passed at this line | 12 | 0 | 10/10 | 0/0 | 2026-11-27 |
| exhaustive | golangci-lint | a switch on an enum type leaves out some of its constants and has no default case | a missed or newly added value falls through the switch silently. | add a case for each constant the message names, or a default case | 9 | 12 | 9/9 | 10/10 | 2026-11-27 |
| dupword | golangci-lint | a comment or a string repeats a word, as in "the the" | a repeated word is a typo that ends up in the documentation and in messages. | delete the repeated word | 3 | 0 | 3/3 | 0/0 | 2026-11-27 |
| errchkjson | golangci-lint | the error of json.Marshal is thrown away with \_ | Marshal fails on values it cannot encode, and the caller then sends empty or partial output. | check the error that json.Marshal returns, or suppress with //nolint:errchkjson // \<reason\> | 4 | 3 | 4/4 | 3/3 | 2026-11-27 |
| gocritic | golangci-lint | code that go-critic's default checks mark as a likely bug or a needlessly hard form | such forms often hide bugs, such as an append whose result shares memory with another slice. | rewrite the code as the message says, or suppress with //nolint:gocritic // \<reason\> | 5 | 6 | 5/5 | 6/6 | 2026-11-27 |
| ineffassign | golangci-lint | a value is assigned to a variable and never read | the assignment does nothing, and often a check or a use of the value was forgotten. | remove the assignment, or use the value before it is overwritten | 2 | 0 | 2/2 | 0/0 | 2026-11-27 |
| nilerr | golangci-lint | a function checks that err is not nil and then returns a nil error | the caller sees success and carries on with an empty result. | return the error (wrap it with fmt.Errorf and %w to add context), or suppress with //nolint:nilerr // \<reason\> | 1 | 6 | 1/1 | 6/4 | 2026-11-27 |
| bodyclose | golangci-lint | an HTTP response body is never closed | the connection leaks and is not reused. | right after the error check, add defer func() { \_ = resp.Body.Close() }() | 0 | 42 | 0/0 | 10/2 | 2026-11-27 |
| makezero | golangci-lint | a slice is made with a length and then appended to | the result starts with that many zero values before the appended ones. | make it with length 0 and a capacity, make(\[\]T, 0, n), or assign by index instead of append | 0 | 4 | 0/0 | 4/4 | 2026-11-27 |
| unused | golangci-lint | an unexported function, type, constant, variable or field is never used | dead code misleads the reader and can hide a call that was forgotten. | delete the declaration, or call it where it was meant to be called | 15 | 4 | 10/0 | 4/4 | 2026-11-27 |
| wastedassign | golangci-lint | a variable gets a value that every path overwrites before reading it | the first value is dead and makes the reader think it matters. | declare the variable with var instead (var port int), or remove the first assignment | 2 | 2 | 2/2 | 2/2 | 2026-11-27 |
| recvcheck | golangci-lint | one type mixes pointer and value receivers | a value-receiver method works on a copy, so callers can read or change a stale value. | give every method of the type the same receiver kind, usually a pointer: func (c \*T) | 0 | 1 | 0/0 | 1/1 | 2026-11-27 |
| copyloopvar | golangci-lint | a loop variable is copied with x := x | since Go 1.22 each iteration has its own variable, so the copy is dead code that suggests a bug that is not there. | delete the line x := x | 0 | 0 | 0/0 | 0/0 | 2026-11-27 |
| durationcheck | golangci-lint | two time.Duration values are multiplied | the result is the wait times a billion or more, not the wait that was meant. | multiply a plain number by the unit, time.Duration(n) \* time.Second, or use the Duration as it is | 0 | 0 | 0/0 | 0/0 | 2026-11-27 |
| gocheckcompilerdirectives | golangci-lint | a //go: directive is misspelled or has a space before go: | the compiler and go generate ignore it without an error, so it silently does nothing. | write the directive as //go:\<name\> with no space, spelled as in the Go documentation | 0 | 0 | 0/0 | 0/0 | 2026-11-27 |
| goimports | golangci-lint | an import block is not as goimports writes it, such as an import of a package whose name differs from its folder | one form of imports keeps diffs small and shows which package a name comes from. | go tool floor fix | 0 | 0 | 0/0 | 0/0 | 2026-11-27 |
| misspell | golangci-lint | a comment, string or name holds a common English misspelling | misspellings make documentation, messages and searches harder to use. | correct the spelling as the message gives it | 0 | 0 | 0/0 | 0/0 | 2026-11-27 |
| nilnesserr | golangci-lint | after checking one error, the code returns another error variable that is nil there | the caller sees success although the call failed. | return the error that the if statement just checked | 0 | 0 | 0/0 | 0/0 | 2026-11-27 |
| nolintlint | golangci-lint | a suppression is not in the one form or suppresses nothing, or a comment silences a rule outside //nolint | a bypass that is not in the one form is easy to miss in review, and a stale one hides the next real finding on its line. | write //nolint:\<rule\> // \<reason\> at the end of the line it is for, naming only rules of this floor, or delete the comment | 0 | 1 | 0/0 | 1/1 | 2026-11-27 |
| reassign | golangci-lint | code assigns a new value to an error variable of another package | every errors.Is check against that variable, in all packages, then changes meaning. | declare your own error variable in your package and leave the other package's variable alone | 0 | 0 | 0/0 | 0/0 | 2026-11-27 |
| unconvert | golangci-lint | a value is converted to the type it already has | the conversion does nothing and hides what the types really are. | remove the conversion | 0 | 0 | 0/0 | 0/0 | 2026-11-27 |
| usetesting | golangci-lint | a test calls os.Setenv, os.MkdirTemp, os.CreateTemp or os.Chdir instead of the testing method | the change outlives the test and leaks into the tests that run after it. | use t.Setenv, t.TempDir or t.Chdir, as the message says | 0 | 0 | 0/0 | 0/0 | 2026-11-27 |

## deadexport

| Rule | Tool | Defect class | Why | Fix | Findings on rollproof | Findings on github/gh-actions-lock | Read sample on rollproof | Read sample on github/gh-actions-lock | Time on rollproof (ms) | Time on github/gh-actions-lock (ms) | Date |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| deadexport | gofloor | an exported function or method that only this module can call is reached by none of its programs, tests or exported API | dead code misleads the reader and can hide a call that was forgotten. | delete it, or call it where it was meant to be called; if only a build this floor does not make calls it, such as a file for another system or architecture, one that imports "C", one behind //go:build ignore or tools, or one behind a second build tag, suppress with //nolint:deadexport // \<reason\> | not measured: the evidence of this row is not taken yet | not measured: the evidence of this row is not taken yet | not measured: the evidence of this row is not taken yet | not measured: the evidence of this row is not taken yet | not measured: the evidence of this row is not taken yet | not measured: the evidence of this row is not taken yet | 2026-12-13 |

## vulnerabilities

| Rule | Tool | Defect class | Why | Fix | Time on rollproof (ms) | Time on github/gh-actions-lock (ms) | Date |
| --- | --- | --- | --- | --- | --- | --- | --- |
| vulnerabilities | govulncheck | a dependency or the standard library has a known vulnerability whose fix is published | a published vulnerability is the first thing an attacker tries, and its fix is there to take. | - | 37100 | 1800 | 2026-11-27 |

## test

| Rule | Tool | Defect class | Why | Fix | Time on rollproof (ms) | Time on github/gh-actions-lock (ms) | Date |
| --- | --- | --- | --- | --- | --- | --- | --- |
| test | go | a test fails, races or depends on the order of tests | a failing test, a data race or an order dependence is a defect that otherwise ships. | - | 45200 | 4000 | 2026-11-27 |

## crap

| Rule | Tool | Defect class | Why | Fix | Findings on rollproof | Findings on github/gh-actions-lock | Read sample on rollproof | Read sample on github/gh-actions-lock | Time on rollproof (ms) | Time on github/gh-actions-lock (ms) | Date |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| crap | gofloor | a function has many branches and tests run too few of its statements, or it has 30 branches or more | branchy code that tests do not run, or that is too large to test whole, breaks unseen at the next change. | add tests that run more of the function's statements, or split it; from 30 branches only a split clears it | 138 | 26 | 10/10 | 10/10 | 39800 | 2900 | 2026-11-30 |
