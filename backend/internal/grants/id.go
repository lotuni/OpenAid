package grants

import "crypto/rand"

// NewID issues an opaque ID for one allocation from one donation to one resident.
func NewID() string {
	return "grant_" + rand.Text()
}
