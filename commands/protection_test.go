package commands_test

import (
	"testing"

	"app/commands"
)

func TestTheDatabaseCannotBeWiped(t *testing.T) {
	refused := [][]string{
		{"migrate:fresh"},
		{"migrate:fresh", "--force", "--seed"},
		{"--no-interaction", "migrate:fresh"},
	}
	for _, args := range refused {
		if commands.RefuseDestructive(args) == nil {
			t.Errorf("%v would wipe the database", args)
		}
	}

	allowed := [][]string{nil, {"serve"}, {"migrate"}, {"migrate", "--force"}, {"migrate:status"}}
	for _, args := range allowed {
		if err := commands.RefuseDestructive(args); err != nil {
			t.Errorf("%v is refused: %v", args, err)
		}
	}
}
