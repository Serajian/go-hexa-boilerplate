package dto

import (
	"testing"
	"time"
)

func TestCreateGameRequestValidateNamesEveryMissingField(t *testing.T) {
	t.Parallel()
	err := (&CreateGameRequest{Name: "cup"}).Validate()

	want := "missing default_league_id, end_date, start_date, status"
	if err == nil || err.Error() != want {
		t.Errorf("Validate() = %v, want %s", err, want)
	}
}

func TestCreateGameRequestValidateAcceptsACompleteRequest(t *testing.T) {
	t.Parallel()
	now := time.Now()
	req := CreateGameRequest{
		Name: "cup", DefaultLeagueID: 1, StartDate: now, EndDate: now, Status: "ACTIVE",
	}

	if err := req.Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}
