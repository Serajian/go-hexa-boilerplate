package config

// FirstAdminConfig is the admin the app creates when it starts, unless there is
// already a user with that username.
type FirstAdminConfig struct {
	Username string
	Password string
}

func initFirstAdminConfig(e *env) FirstAdminConfig {
	e.required(
		envFirstAdminPassword,
		"",
	) // only the check: it trims, and a password is kept as it is
	return FirstAdminConfig{
		Username: e.required(envFirstAdminUsername, ""),
		Password: e.str(envFirstAdminPassword, ""),
	}
}
