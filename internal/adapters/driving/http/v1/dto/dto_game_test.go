package dto

import (
	"strings"
	"testing"
	"time"
)

func TestCreateGameRequestValidateNamesEveryMissingField(t *testing.T) {
	t.Parallel()
	err := (&CreateGameRequest{Name: "cup"}).Validate()

	want := "default_league_id is required\nend_date is required\n" +
		"start_date is required\nstatus is required"
	if err == nil || err.Error() != want {
		t.Errorf("Validate() = %v, want:\n%s", err, want)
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

func TestUpdateGameRequestValidateRequiresTheID(t *testing.T) {
	t.Parallel()
	err := (&UpdateGameRequest{}).Validate()

	if err == nil || !strings.Contains(err.Error(), "id is required") {
		t.Errorf("Validate() = %v, want id is required", err)
	}
}
