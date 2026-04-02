package config

func initKeys() *KeysConst {
	return &KeysConst{
		Api: ApiConstKeys{
			UserData: "user_data",
			Email:    "email",
			ID:       "id",
			OTP:      "otp",
			Sender:   "sender",
			Receiver: "receiver",
		},
		Cache: CacheConstKeys{
			Invalidation: "cache:invalidation",
			Separator:    ":",
			Prefix:       "cache",
		},
	}
}

type KeysConst struct {
	Api   ApiConstKeys
	Cache CacheConstKeys
}

type ApiConstKeys struct {
	UserData string
	Email    string
	ID       string
	OTP      string
	Sender   string
	Receiver string
}

type CacheConstKeys struct {
	Invalidation string
	Separator    string
	Prefix       string
}
