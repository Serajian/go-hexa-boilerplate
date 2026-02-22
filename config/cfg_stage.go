package config

type StageENV struct {
	key   string
	local string
	dev   string
	prod  string
}

func initStage() *StageENV {
	return &StageENV{
		key:   "BART_ENV",
		local: "local",
		dev:   "dev",
		prod:  "prod",
	}
}

func (s *StageENV) Key() string   { return s.key }
func (s *StageENV) Local() string { return s.local }
func (s *StageENV) Dev() string   { return s.dev }
func (s *StageENV) Prod() string  { return s.prod }
