package guard

import (
	"context"
	"log/slog"
	"math"
	"net/netip"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis_rate/v10"

	"app/source/database/model"
	"app/source/dependencies/exception"
	"app/source/language"
)

const limiterTimeout = 250 * time.Millisecond

func (g Guard) LimitByAddress(name string, requests int, per time.Duration) gin.HandlerFunc {
	return check(func(c *gin.Context) error { return g.Limit(c, name+":"+address(c), requests, per) })
}

func (g Guard) LimitByUser(name string, requests int, per time.Duration) gin.HandlerFunc {
	return check(func(c *gin.Context) error {
		return g.Limit(c, name+":"+Current[model.User](c).ID.String(), requests, per)
	})
}

func (g Guard) Limit(c *gin.Context, key string, requests int, per time.Duration) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(c.Request.Context()), limiterTimeout)
	defer cancel()

	result, err := g.limiter.Allow(ctx, key, redis_rate.Limit{Rate: requests, Burst: requests, Period: per})
	if err != nil {
		slog.ErrorContext(ctx, "rate limit not checked", "path", c.FullPath(), "error", err)
		return nil
	}
	if result.Allowed > 0 {
		return nil
	}
	c.Header("Retry-After", strconv.Itoa(int(math.Ceil(result.RetryAfter.Seconds()))))
	return exception.TooManyRequests(language.TooManyRequests)
}

func address(c *gin.Context) string {
	ip, err := netip.ParseAddr(c.ClientIP())
	if err != nil || ip.Is4() {
		return c.ClientIP()
	}
	network, _ := ip.Prefix(64)
	return network.String()
}
