package commands

import (
	"errors"
	"slices"
)

var errDestructive = errors.New("migrate:fresh deletes the whole database and is switched off; run migrate instead")

func RefuseDestructive(args []string) error {
	if slices.Contains(args, "migrate:fresh") {
		return errDestructive
	}

	return nil
}
