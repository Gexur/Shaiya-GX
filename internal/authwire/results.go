package authwire

import "errors"

// 0xA102 result codes GX adds beyond the original ones, so the client can tell
// these apart from rejected credentials.
const (
	ResultStorageError uint8 = 253
	ResultRateLimited  uint8 = 254
)

// ErrCredentials rejects credentials before they are sent.
var ErrCredentials = errors.New("credentials exceed UTF-8 byte limits (18/128) or contain invalid text")
