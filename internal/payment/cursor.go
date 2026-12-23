package payment

import (
	"encoding/base64"
	"encoding/json"
	"regexp"
	"time"
)

// cursor is the position of the last payment of a page.
type cursor struct {
	CreatedAt     time.Time `json:"t"`
	TransactionID string    `json:"id"`
}

func (c cursor) encode() (string, error) {
	raw, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func decodeCursor(s string) (cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return cursor{}, ErrInvalidCursor
	}
	var c cursor
	if err := json.Unmarshal(raw, &c); err != nil || !isUUID(c.TransactionID) {
		return cursor{}, ErrInvalidCursor
	}
	return c, nil
}

var uuidPattern = regexp.MustCompile(`\A[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}\z`)

// isUUID accepts only the usual form with hyphens, which is the one we return.
func isUUID(s string) bool {
	return uuidPattern.MatchString(s)
}
