package media

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"

	"go.laravel.com/config"
)

type Library struct {
	environment string
	salt        string
}

func NewLibrary(environment, salt string) Library {
	return Library{environment: environment, salt: salt}
}

func FromEnv(env *config.Env) Library {
	return NewLibrary(env.String("APP_ENV"), env.String("MEDIA_HASH_SALT"))
}

func (l Library) Directory(table string, id int64) (string, error) {
	if l.salt == "" {
		return "", errors.New("MEDIA_HASH_SALT is not set; refusing to build a guessable media path")
	}
	if id == 0 {
		return "", errors.New("a media directory needs a stored record")
	}

	sum := md5.Sum([]byte(l.salt + strconv.FormatInt(id, 10)))
	hash := hex.EncodeToString(sum[:])

	return strings.Join([]string{l.environment, table, hash[:2], hash[2:4], hash[4:6], hash[6:]}, "/"), nil
}
