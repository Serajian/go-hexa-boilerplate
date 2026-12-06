package event

import (
	"context"
	"encoding/json"

	"github.com/Serajian/go-hexa-boilerplate/internal/adapters/driving/messageconsumer/dto"
	"github.com/Serajian/go-hexa-boilerplate/internal/usecase/gameevents"
)

// gameEvents is what this handler needs from the game events use cases.
type gameEvents interface {
	OnCreated(ctx context.Context, in gameevents.GameCreatedInput) error
}

// GameTopics names the game topics. It mirrors config's TopicsConfig.Game
// field for field, so bootstrap converts the whole group.
type GameTopics struct {
	Created string
}

type GameHandler struct {
	uc     gameEvents
	topics GameTopics
}

func NewGameHandler(uc gameEvents, topics GameTopics) *GameHandler {
	return &GameHandler{uc: uc, topics: topics}
}

// RegisterRoutes hands each topic and its handler to handle, which mounts it
// behind the middleware.
func (gh *GameHandler) RegisterRoutes(handle func(topic string, h handlerFunc)) {
	handle(gh.topics.Created, gh.created)
}

func (gh *GameHandler) created(ctx context.Context, _, value []byte, _ map[string]string) error {
	var msg dto.GameMessage
	if err := json.Unmarshal(value, &msg); err != nil {
		return errMalformed.Wrap(err)
	}
	return gh.uc.OnCreated(ctx, gameevents.GameCreatedInput{
		ID:              msg.ID,
		Name:            msg.Name,
		DefaultLeagueID: msg.DefaultLeagueID,
		StartDate:       msg.StartDate,
		EndDate:         msg.EndDate,
		Status:          msg.Status,
	})
}
