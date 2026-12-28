package notifications

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/broadcast"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

const (
	ChannelPrefix = "users."

	// Laravel Echo's notification() listens for exactly this name.
	ArrivedEvent = `Illuminate\Notifications\Events\BroadcastNotificationCreated`
)

type Content struct {
	Title string  `json:"title"`
	Body  *string `json:"body"`
	Icon  string  `json:"icon"`
	URL   *string `json:"url"`
}

type Notification struct {
	ID             string
	Type           string
	NotifiableType string
	NotifiableID   int64
	Data           db.JSON[Content]
	ReadAt         *time.Time
	CreatedAt      *time.Time
	UpdatedAt      *time.Time
}

type Message interface {
	Type() string
	Content() Content
}

func Channel(user models.User) string {
	return ChannelPrefix + user.AuthIdentifier()
}

func Send(ctx context.Context, message Message, recipients ...models.User) error {
	if len(recipients) == 0 {
		return nil
	}

	rows := make([]Notification, 0, len(recipients))
	for _, recipient := range recipients {
		rows = append(rows, Notification{
			ID:             str.UUID(),
			Type:           message.Type(),
			NotifiableType: model.MorphName[models.User](),
			NotifiableID:   recipient.ID,
			Data:           db.NewJSON(message.Content()),
		})
	}
	if err := model.InsertMany(ctx, rows); err != nil {
		return err
	}
	announce(ctx, rows, recipients)

	return nil
}

func announce(ctx context.Context, rows []Notification, recipients []models.User) {
	for index, recipient := range recipients {
		payload := map[string]any{"id": rows[index].ID, "type": rows[index].Type}
		if err := broadcast.Send(ctx, broadcast.Private(Channel(recipient)), ArrivedEvent, payload); err != nil {
			laravel.Report(ctx, err)
		}
	}
}

func Of(userID int64) *model.Builder[Notification] {
	return model.Query[Notification]().
		WhereEq("notifiable_type", model.MorphName[models.User]()).
		WhereEq("notifiable_id", userID)
}

func Unread(ctx context.Context, userID int64) (int, error) {
	return Of(userID).WhereNull("read_at").Count(ctx)
}

func MarkRead(ctx context.Context, unread *model.Builder[Notification]) error {
	_, err := unread.WhereNull("read_at").Update(ctx, db.Values{"read_at": date.Now(ctx)})

	return err
}
