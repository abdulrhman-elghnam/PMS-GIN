package service

import (
	"context"
	"crypto/rand"
	"fmt"
	"math/big"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	CodeLifetime = 10 * time.Minute

	codePrefix    = "code:"
	maxWrongCodes = 5
)

var useCode = redis.NewScript(`
local saved = redis.call('HGET', KEYS[1], 'code')
if saved == ARGV[1] then
	redis.call('DEL', KEYS[1])
	return 1
end
if saved and redis.call('HINCRBY', KEYS[1], 'wrong', 1) >= tonumber(ARGV[2]) then
	redis.call('DEL', KEYS[1])
end
return 0`)

type Codes struct {
	client   *redis.Client
	security Security
}

func NewCodes(client *redis.Client, security Security) Codes { return Codes{client, security} }

func (c Codes) Create(ctx context.Context, purpose, email string) (string, error) {
	number, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", err
	}
	code, key := fmt.Sprintf("%06d", number), codeKey(purpose, email)
	_, err = c.client.TxPipelined(ctx, func(save redis.Pipeliner) error {
		save.Del(ctx, key)
		save.HSet(ctx, key, "code", c.security.HashCode(key+":"+code))
		save.Expire(ctx, key, CodeLifetime)
		return nil
	})
	return code, err
}

func (c Codes) Use(ctx context.Context, purpose, email, code string) (valid bool, err error) {
	key := codeKey(purpose, email)
	return useCode.Run(ctx, c.client, []string{key}, c.security.HashCode(key+":"+code), maxWrongCodes).Bool()
}

func codeKey(purpose, email string) string { return codePrefix + purpose + ":" + email }
