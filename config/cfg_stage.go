package config

type StageENV struct {
	Key   string
	Local string
	Dev   string
	Prod  string
}

func initStage() *StageENV {
	return &StageENV{
		Key:   "BART_ENV",
		Local: "local",
		Dev:   "dev",
		Prod:  "prod",
	}
}
