// Package tid makes and reads atproto timestamp IDs (TIDs).
package tid

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"sync"
	"time"
)

// TID is an atproto timestamp ID, such as "3jzfcijpj2z2a".
//
// A record is identified by its author, record type and TID, never by TID
// alone. The atproto spec warns: "uniqueness of TIDs can not be guaranteed.
// An adversarial party can easily create new records reusing known TIDs."
//
// Make one with New or Parse; Time and ClockID assume a valid TID.
type TID string

const (
	alphabet   = "234567abcdefghijklmnopqrstuvwxyz"
	firstChars = "234567abcdefghij"
	length     = 13
	clockBits  = 10
	timeMask   = 1<<53 - 1
)

var (
	mu      sync.Mutex
	last    int64
	clockID = uint64(rand.IntN(1 << clockBits))
)

// New makes a TID for now. TIDs made by one process always increase and
// never repeat, even if the system clock stalls or goes backwards.
func New() TID {
	return next(time.Now().UnixMicro())
}

func next(micros int64) TID {
	mu.Lock()
	if micros <= last {
		micros = last + 1
	}
	last = micros
	mu.Unlock()

	v := uint64(micros)<<clockBits | clockID
	var b [length]byte
	for i := length - 1; i >= 0; i-- {
		b[i] = alphabet[v&31]
		v >>= 5
	}
	return TID(b[:])
}

// Parse accepts any valid TID, whatever time it holds, as atproto does.
func Parse(s string) (TID, error) {
	if len(s) != length || !strings.ContainsRune(firstChars, rune(s[0])) {
		return "", fmt.Errorf("invalid TID %q", s)
	}
	for i := 1; i < length; i++ {
		if !strings.ContainsRune(alphabet, rune(s[i])) {
			return "", fmt.Errorf("invalid TID %q", s)
		}
	}
	return TID(s), nil
}

// Time is when the TID says it was made, in UTC. Lists never sort by it: a
// client with a wrong clock can send any time.
func (t TID) Time() time.Time {
	return time.UnixMicro(int64(t.value() >> clockBits & timeMask)).UTC()
}

// ClockID is the random number, 0 to 1023, that the making process picked at
// startup.
func (t TID) ClockID() int {
	return int(t.value() & (1<<clockBits - 1))
}

func (t TID) String() string { return string(t) }

func (t TID) value() uint64 {
	var v uint64
	for i := 0; i < len(t); i++ {
		v = v<<5 | uint64(strings.IndexByte(alphabet, t[i]))
	}
	return v
}
