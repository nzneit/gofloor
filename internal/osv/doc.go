// Package osv holds the OSV archive for Go that gofloor keeps in its cache
// folder: its refresh from the public file at most once a day, the reading of
// every record, and the judgement of one module's dependencies against the
// records that count, those whose id or an alias begins with MAL-. Keeps
// nothing between runs but the archive and the time of its last successful
// refresh.
package osv
