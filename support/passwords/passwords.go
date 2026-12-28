package passwords

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/hash"
	"go.laravel.com/httpclient"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

const (
	leaksURL    = "https://api.pwnedpasswords.com/range/"
	leakTimeout = 5 * time.Second
)

var errLeaked = errors.New("This password has appeared in a data leak. Please choose a different password.")

var strong = rule.Password.Min(12).Letters().MixedCase().Numbers().Symbols()

type acceptable struct{}

var Acceptable validation.Rule = acceptable{}

func (acceptable) Validate(ctx context.Context, field validation.Field) error {
	if text, ok := field.Value.(string); ok && text == "" {
		return nil
	}
	if err := hash.Password.Validate(ctx, field); err != nil {
		return err
	}
	if config.From(ctx).App.Env != config.Production {
		return rule.Password.Min(8).Validate(ctx, field)
	}
	if err := strong.Validate(ctx, field); err != nil {
		return err
	}
	if text, _ := field.Value.(string); leaked(ctx, text) {
		return errLeaked
	}

	return nil
}

func leaked(ctx context.Context, password string) bool {
	sum := sha1.Sum([]byte(password))
	digest := strings.ToUpper(hex.EncodeToString(sum[:]))

	res, err := httpclient.Timeout(leakTimeout).EnsureSuccessful().Get(ctx, leaksURL+digest[:5])
	if err != nil {
		return false
	}

	lines := bufio.NewScanner(strings.NewReader(res.Text()))
	for lines.Scan() {
		suffix, count, _ := strings.Cut(strings.TrimSpace(lines.Text()), ":")
		if suffix == digest[5:] && count != "0" {
			return true
		}
	}

	return false
}
