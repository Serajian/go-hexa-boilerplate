package model

type Topic string

const (
	HCTopic  Topic = "HC"
	AppTopic Topic = "APP"
)

func (t *Topic) String() string {
	return string(*t)
}
