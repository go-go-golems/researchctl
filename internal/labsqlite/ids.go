package labsqlite

import (
	"crypto/rand"
	"time"

	"github.com/oklog/ulid"
)

func newRunID() string     { return "run_" + newULID() }
func newAttemptID() string { return "attempt_" + newULID() }

func newULID() string {
	return ulid.MustNew(ulid.Timestamp(time.Now().UTC()), rand.Reader).String()
}
