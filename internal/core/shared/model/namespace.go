package model

type NamespaceType string

const (
	GameNs NamespaceType = "game"
)

func (n NamespaceType) String() string {
	return string(n)
}
