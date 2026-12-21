package httpresponse

import (
	"encoding/json"
	"time"
)

// Timestamp is an instant in a response body: RFC 3339 in UTC, whole seconds.
// The zone is the client's job.
type Timestamp time.Time

// MarshalJSON writes the instant as a JSON string.
func (t Timestamp) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(t).UTC().Format(time.RFC3339))
}
