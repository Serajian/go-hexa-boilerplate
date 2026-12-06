package dto

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Validate reports every required field the request lacks.
func (r *LoginRequest) Validate() error {
	return required(map[string]bool{
		"username": r.Username != "",
		"password": r.Password != "",
	})
}

type LoginResponse struct {
	Token string `json:"token"`
}
