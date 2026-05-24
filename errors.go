package composego

import "errors"

// errNotFound is returned by ResolveBinary when neither `docker compose`
// nor `docker-compose` is available on PATH. Exported via ErrBinaryNotFound
// for callers that want errors.Is() checks.
var errNotFound = errors.New("composego: neither `docker compose` nor `docker-compose` found on PATH")

// ErrBinaryNotFound is the sentinel returned when no compose binary is
// available. Wrap-aware: use with errors.Is.
var ErrBinaryNotFound = errNotFound
