package crawler

import "errors"

var ErrAuthorizationRequired = errors.New("campus news synchronization is disabled until source authorization is recorded")

// Fetch is deliberately disabled. Enable a source-specific implementation only after
// robots.txt, copyright terms, rate limits, and written authorization are reviewed.
func Fetch() error { return ErrAuthorizationRequired }
