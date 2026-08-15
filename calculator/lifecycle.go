package calculator

import (
	"time"
	"example.com/go54/ledger"
)

func Expire(store *ledger.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
