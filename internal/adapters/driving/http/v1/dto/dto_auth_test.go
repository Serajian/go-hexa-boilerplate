package dto

import "testing"

func TestLoginRequestValidateNamesEveryMissingField(t *testing.T) {
	t.Parallel()
	for want, req := range map[string]LoginRequest{
		"password is required\nusername is required": {},
		"password is required":                       {Username: "ali"},
		"username is required":                       {Password: "secret"},
	} {
		if err := req.Validate(); err == nil || err.Error() != want {
			t.Errorf("Validate() of %+v = %v, want:\n%s", req, err, want)
		}
	}
}

func TestLoginRequestValidateAcceptsACompleteRequest(t *testing.T) {
	t.Parallel()
	req := LoginRequest{Username: "ali", Password: "secret"}

	if err := req.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}
