package config

import "strings"

func initKeys() *KeysConst {
	separator := ":"

	return &KeysConst{
		Api: ApiConstKeys{
			UserData: "user_data",
			Email:    "email",
			ID:       "id",
			OTP:      "otp",
			Sender:   "sender",
			Receiver: "receiver",
		},
		Cache: cache{
			InvalidationKey: joinKey(separator, "CACHE", "INVALIDATION_KEY"),
			ClearSignal:     joinKey(separator, "CACHE", "CLEAR_ALL_SIGNAL"),
			DataKeyPattern:  "CACHE" + separator + "*",
		},
	}
}

type KeysConst struct {
	Api   ApiConstKeys
	Cache cache
}

type ApiConstKeys struct {
	UserData string
	Email    string
	ID       string
	OTP      string
	Sender   string
	Receiver string
}

type cache struct {
	InvalidationKey string
	ClearSignal     string
	DataKeyPattern  string
}

func joinKey(separator string, parts ...string) string {
	return strings.Join(parts, separator)
}
