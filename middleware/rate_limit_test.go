package middleware

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-contrib/static"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var inMemoryRateLimitTestIPSeq atomic.Uint32

func useRateLimitMiniRedis(t *testing.T) (*miniredis.Miniredis, *redis.Client) {
	t.Helper()

	previousRedisEnabled := common.RedisEnabled
	previousRedisClient := common.RDB
	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	require.NoError(t, redisClient.Ping(context.Background()).Err())

	common.RedisEnabled = true
	common.RDB = redisClient
	t.Cleanup(func() {
		_ = redisClient.Close()
		common.RedisEnabled = previousRedisEnabled
		common.RDB = previousRedisClient
	})

	return redisServer, redisClient
}

func performRateLimitRequest(router http.Handler, path string, remoteAddr string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	request.RemoteAddr = remoteAddr
	router.ServeHTTP(recorder, request)
	return recorder
}

func TestRedisIPRateLimiterThresholdTTLAndNamespace(t *testing.T) {
	gin.SetMode(gin.TestMode)
	redisServer, _ := useRateLimitMiniRedis(t)

	router := gin.New()
	require.NoError(t, router.SetTrustedProxies(nil))
	router.GET("/limited", rateLimitFactory(2, 37, "TEST"), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	remoteAddr := "192.0.2.10:12345"
	legacyKey := "rateLimit:TEST192.0.2.10"
	_, err := redisServer.Push(legacyKey, "legacy-list-entry")
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/limited", remoteAddr).Code)
	assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/limited", remoteAddr).Code)
	limitedResponse := performRateLimitRequest(router, "/limited", remoteAddr)
	assert.Equal(t, http.StatusTooManyRequests, limitedResponse.Code)
	assert.Equal(t, "37", limitedResponse.Header().Get("Retry-After"))

	key := redisIPRateLimitKey("TEST", "192.0.2.10")
	count, err := redisServer.Get(key)
	require.NoError(t, err)
	assert.Equal(t, "3", count)
	assert.Equal(t, 37*time.Second, redisServer.TTL(key))
	assert.True(t, redisServer.Exists(legacyKey), "the v2 counter must not touch an old list key")
}

func TestRedisUserRateLimiterUsesSharedFixedWindow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	redisServer, _ := useRateLimitMiniRedis(t)

	router := gin.New()
	router.GET(
		"/limited",
		func(c *gin.Context) { c.Set("id", 42) },
		userRateLimitFactory(1, 23, "USER"),
		func(c *gin.Context) { c.Status(http.StatusNoContent) },
	)

	assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/limited", "192.0.2.20:12345").Code)
	assert.Equal(t, http.StatusTooManyRequests, performRateLimitRequest(router, "/limited", "198.51.100.20:12345").Code)

	key := redisUserRateLimitKey("USER", 42)
	assert.True(t, redisServer.Exists(key))
	assert.Equal(t, 23*time.Second, redisServer.TTL(key))
}

func TestRedisEmailVerificationRateLimiterPreservesResponseAndTTL(t *testing.T) {
	gin.SetMode(gin.TestMode)
	redisServer, _ := useRateLimitMiniRedis(t)

	router := gin.New()
	require.NoError(t, router.SetTrustedProxies(nil))
	router.GET("/verify", EmailVerificationRateLimit(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	remoteAddr := "192.0.2.30:12345"
	assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/verify", remoteAddr).Code)
	assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/verify", remoteAddr).Code)
	response := performRateLimitRequest(router, "/verify", remoteAddr)
	assert.Equal(t, http.StatusTooManyRequests, response.Code)
	assert.JSONEq(t, `{"success":false,"message":"Please wait 30 seconds before requesting another verification code.","message_key":"Please wait {{seconds}} seconds before requesting another verification code.","message_params":{"seconds":30}}`, response.Body.String())

	key := redisIPRateLimitKey(EmailVerificationRateLimitMark, "192.0.2.30")
	assert.True(t, redisServer.Exists(key))
	assert.Equal(t, time.Duration(EmailVerificationDuration)*time.Second, redisServer.TTL(key))
}

func TestRedisFixedWindowIsAtomicUnderConcurrency(t *testing.T) {
	redisServer, _ := useRateLimitMiniRedis(t)
	const (
		requestCount = 20
		maximumCount = 7
		duration     = int64(41)
	)
	key := redisIPRateLimitKey("CONCURRENT", "192.0.2.40")

	var allowedCount atomic.Int64
	errorsFound := make(chan error, requestCount)
	var waitGroup sync.WaitGroup
	waitGroup.Add(requestCount)
	for range requestCount {
		go func() {
			defer waitGroup.Done()
			allowed, _, _, err := redisFixedWindowTake(context.Background(), key, maximumCount, duration)
			if err != nil {
				errorsFound <- err
				return
			}
			if allowed {
				allowedCount.Add(1)
			}
		}()
	}
	waitGroup.Wait()
	close(errorsFound)
	for err := range errorsFound {
		require.NoError(t, err)
	}

	assert.Equal(t, int64(maximumCount), allowedCount.Load())
	count, err := redisServer.Get(key)
	require.NoError(t, err)
	assert.Equal(t, "20", count)
	assert.Equal(t, time.Duration(duration)*time.Second, redisServer.TTL(key))
}

func TestRedisFixedWindowResetsAtBoundary(t *testing.T) {
	redisServer, _ := useRateLimitMiniRedis(t)
	const duration = int64(10)
	key := redisIPRateLimitKey("BOUNDARY", "192.0.2.50")

	for range 2 {
		allowed, _, _, err := redisFixedWindowTake(context.Background(), key, 2, duration)
		require.NoError(t, err)
		assert.True(t, allowed)
	}
	allowed, _, _, err := redisFixedWindowTake(context.Background(), key, 2, duration)
	require.NoError(t, err)
	assert.False(t, allowed)

	// This reset is intentional fixed-window behavior. A client can consume one
	// full allowance immediately before and another immediately after a boundary.
	redisServer.FastForward(time.Duration(duration) * time.Second)
	for range 2 {
		allowed, _, _, err = redisFixedWindowTake(context.Background(), key, 2, duration)
		require.NoError(t, err)
		assert.True(t, allowed)
	}
}

func TestRedisFixedWindowRepairsCounterWithoutTTL(t *testing.T) {
	redisServer, _ := useRateLimitMiniRedis(t)
	const duration = int64(29)
	key := redisIPRateLimitKey("MISSING-TTL", "192.0.2.51")
	redisServer.Set(key, "5")

	allowed, count, ttl, err := redisFixedWindowTake(context.Background(), key, 3, duration)
	require.NoError(t, err)
	assert.False(t, allowed)
	assert.Equal(t, int64(6), count)
	assert.Equal(t, duration, ttl)
	assert.Equal(t, time.Duration(duration)*time.Second, redisServer.TTL(key))

	redisServer.FastForward(time.Duration(duration) * time.Second)
	assert.False(t, redisServer.Exists(key), "a recovered counter must not remain permanently rate-limited")
}

func TestRedisFailurePolicies(t *testing.T) {
	gin.SetMode(gin.TestMode)
	_, redisClient := useRateLimitMiniRedis(t)
	require.NoError(t, redisClient.Close())

	router := gin.New()
	require.NoError(t, router.SetTrustedProxies(nil))
	router.GET("/ip", rateLimitFactory(1, 30, "FAIL-IP"), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	router.GET(
		"/user",
		func(c *gin.Context) { c.Set("id", 7) },
		userRateLimitFactory(1, 30, "FAIL-USER"),
		func(c *gin.Context) { c.Status(http.StatusNoContent) },
	)
	router.GET("/email", EmailVerificationRateLimit(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	ipResponse := performRateLimitRequest(router, "/ip", "192.0.2.60:12345")
	assert.Equal(t, http.StatusInternalServerError, ipResponse.Code)
	assert.Empty(t, ipResponse.Body.String())
	userResponse := performRateLimitRequest(router, "/user", "192.0.2.61:12345")
	assert.Equal(t, http.StatusInternalServerError, userResponse.Code)
	assert.Empty(t, userResponse.Body.String())
	assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/email", "192.0.2.62:12345").Code)
}

func TestRedisRateLimiterRequestContextErrors(t *testing.T) {
	useRateLimitMiniRedis(t)

	canceledContext := func() context.Context {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		return ctx
	}
	expiredContext := func() context.Context {
		ctx, cancel := context.WithDeadline(context.Background(), time.Unix(0, 0))
		cancel()
		return ctx
	}

	tests := []struct {
		name       string
		path       string
		requestCtx func() context.Context
		wantStatus int
		wantLogged bool
	}{
		{name: "IP limiter client canceled", path: "/ip", requestCtx: canceledContext, wantStatus: 499},
		{name: "user limiter client canceled", path: "/user", requestCtx: canceledContext, wantStatus: 499},
		{name: "IP limiter deadline exceeded", path: "/ip", requestCtx: expiredContext, wantStatus: http.StatusInternalServerError, wantLogged: true},
		{name: "user limiter deadline exceeded", path: "/user", requestCtx: expiredContext, wantStatus: http.StatusInternalServerError, wantLogged: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logs bytes.Buffer
			common.LogWriterMu.Lock()
			previousErrorWriter := gin.DefaultErrorWriter
			gin.DefaultErrorWriter = &logs
			common.LogWriterMu.Unlock()
			restoreErrorWriter := func() {
				common.LogWriterMu.Lock()
				gin.DefaultErrorWriter = previousErrorWriter
				common.LogWriterMu.Unlock()
			}
			t.Cleanup(restoreErrorWriter)

			downstreamCalled := false
			downstream := func(c *gin.Context) {
				downstreamCalled = true
				c.Status(http.StatusNoContent)
			}
			router := gin.New()
			require.NoError(t, router.SetTrustedProxies(nil))
			router.GET("/ip", rateLimitFactory(1, 30, "CTX-IP"), downstream)
			router.GET("/user", func(c *gin.Context) { c.Set("id", 9) }, userRateLimitFactory(1, 30, "CTX-USER"), downstream)

			recorder := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(tt.requestCtx(), http.MethodGet, tt.path, nil)
			request.RemoteAddr = "192.0.2.63:12345"
			router.ServeHTTP(recorder, request)
			restoreErrorWriter()

			assert.Equal(t, tt.wantStatus, recorder.Code)
			assert.Empty(t, recorder.Body.String())
			assert.False(t, downstreamCalled)
			assert.Equal(t, tt.wantLogged, strings.Contains(logs.String(), "rate limit check failed"), logs.String())
		})
	}
}

func TestGlobalWebRateLimitCountsFrontendFilesInStaticBucket(t *testing.T) {
	gin.SetMode(gin.TestMode)
	previousWebEnable, previousWebNum, previousWebDuration := common.GlobalWebRateLimitEnable, common.GlobalWebRateLimitNum, common.GlobalWebRateLimitDuration
	previousStaticEnable, previousStaticNum, previousStaticDuration := common.GlobalStaticRateLimitEnable, common.GlobalStaticRateLimitNum, common.GlobalStaticRateLimitDuration
	t.Cleanup(func() {
		common.GlobalWebRateLimitEnable, common.GlobalWebRateLimitNum, common.GlobalWebRateLimitDuration = previousWebEnable, previousWebNum, previousWebDuration
		common.GlobalStaticRateLimitEnable, common.GlobalStaticRateLimitNum, common.GlobalStaticRateLimitDuration = previousStaticEnable, previousStaticNum, previousStaticDuration
	})
	common.GlobalWebRateLimitEnable, common.GlobalWebRateLimitNum, common.GlobalWebRateLimitDuration = true, 2, 41
	common.GlobalStaticRateLimitNum, common.GlobalStaticRateLimitDuration = 2, 43

	frontendDir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(frontendDir, "static", "js"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(frontendDir, "static", "js", "app.js"), []byte("app"), 0o644))
	frontendFS := static.LocalFile(frontendDir, false)

	const clientIP = "192.0.2.70"
	const remoteAddr = clientIP + ":12345"

	t.Run("static limiter disabled by default", func(t *testing.T) {
		redisServer, _ := useRateLimitMiniRedis(t)
		common.GlobalStaticRateLimitEnable = false
		router := gin.New()
		require.NoError(t, router.SetTrustedProxies(nil))
		router.NoRoute(GlobalWebRateLimit(frontendFS), func(c *gin.Context) { c.Status(http.StatusNoContent) })

		for range 5 {
			assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/static/js/app.js", remoteAddr).Code)
		}
		assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/channels", remoteAddr).Code)
		assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/static/js/missing.js", remoteAddr).Code)
		pageResponse := performRateLimitRequest(router, "/channels", remoteAddr)
		assert.Equal(t, http.StatusTooManyRequests, pageResponse.Code)
		assert.Equal(t, "41", pageResponse.Header().Get("Retry-After"))

		webCount, err := redisServer.Get(redisIPRateLimitKey("GW", clientIP))
		require.NoError(t, err)
		assert.Equal(t, "3", webCount)
		assert.False(t, redisServer.Exists(redisIPRateLimitKey("GS", clientIP)))
	})

	t.Run("static limiter enabled uses its own bucket", func(t *testing.T) {
		redisServer, _ := useRateLimitMiniRedis(t)
		common.GlobalStaticRateLimitEnable = true
		router := gin.New()
		require.NoError(t, router.SetTrustedProxies(nil))
		router.NoRoute(GlobalWebRateLimit(frontendFS), func(c *gin.Context) { c.Status(http.StatusNoContent) })

		assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/static/js/app.js", remoteAddr).Code)
		assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/static/js/app.js", remoteAddr).Code)
		staticResponse := performRateLimitRequest(router, "/static/js/app.js", remoteAddr)
		assert.Equal(t, http.StatusTooManyRequests, staticResponse.Code)
		assert.Equal(t, "43", staticResponse.Header().Get("Retry-After"))
		assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/channels", remoteAddr).Code)

		staticCount, err := redisServer.Get(redisIPRateLimitKey("GS", clientIP))
		require.NoError(t, err)
		assert.Equal(t, "3", staticCount)
		webCount, err := redisServer.Get(redisIPRateLimitKey("GW", clientIP))
		require.NoError(t, err)
		assert.Equal(t, "1", webCount)
	})
}

func TestAuthRefreshAndTokenUsageRateLimitsUseIndependentBuckets(t *testing.T) {
	gin.SetMode(gin.TestMode)

	assert.True(t, common.AuthRefreshRateLimitEnable)
	assert.Equal(t, 300, common.AuthRefreshRateLimitNum)
	assert.Equal(t, int64(10*60), common.AuthRefreshRateLimitDuration)
	assert.True(t, common.TokenUsageRateLimitEnable)
	assert.Equal(t, 300, common.TokenUsageRateLimitNum)
	assert.Equal(t, int64(10*60), common.TokenUsageRateLimitDuration)
	assert.Equal(t, 20, common.CriticalRateLimitNum)
	assert.Equal(t, int64(20*60), common.CriticalRateLimitDuration)
	assert.LessOrEqual(t, time.Duration(common.AuthRefreshRateLimitDuration)*time.Second, common.RateLimitKeyExpirationDuration)
	assert.LessOrEqual(t, time.Duration(common.TokenUsageRateLimitDuration)*time.Second, common.RateLimitKeyExpirationDuration)

	previousCriticalEnable, previousCriticalNum, previousCriticalDuration := common.CriticalRateLimitEnable, common.CriticalRateLimitNum, common.CriticalRateLimitDuration
	previousAuthRefreshEnable, previousAuthRefreshNum, previousAuthRefreshDuration := common.AuthRefreshRateLimitEnable, common.AuthRefreshRateLimitNum, common.AuthRefreshRateLimitDuration
	previousTokenUsageEnable, previousTokenUsageNum, previousTokenUsageDuration := common.TokenUsageRateLimitEnable, common.TokenUsageRateLimitNum, common.TokenUsageRateLimitDuration
	t.Cleanup(func() {
		common.CriticalRateLimitEnable, common.CriticalRateLimitNum, common.CriticalRateLimitDuration = previousCriticalEnable, previousCriticalNum, previousCriticalDuration
		common.AuthRefreshRateLimitEnable, common.AuthRefreshRateLimitNum, common.AuthRefreshRateLimitDuration = previousAuthRefreshEnable, previousAuthRefreshNum, previousAuthRefreshDuration
		common.TokenUsageRateLimitEnable, common.TokenUsageRateLimitNum, common.TokenUsageRateLimitDuration = previousTokenUsageEnable, previousTokenUsageNum, previousTokenUsageDuration
	})

	t.Run("isolated redis buckets and Retry-After", func(t *testing.T) {
		redisServer, _ := useRateLimitMiniRedis(t)
		common.CriticalRateLimitEnable, common.CriticalRateLimitNum, common.CriticalRateLimitDuration = true, 1, 120
		common.AuthRefreshRateLimitEnable, common.AuthRefreshRateLimitNum, common.AuthRefreshRateLimitDuration = true, 2, 41
		common.TokenUsageRateLimitEnable, common.TokenUsageRateLimitNum, common.TokenUsageRateLimitDuration = true, 2, 43

		router := gin.New()
		require.NoError(t, router.SetTrustedProxies(nil))
		router.GET("/usage", TokenUsageRateLimit(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
		router.GET("/refresh", AuthRefreshRateLimit(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
		router.GET("/critical", CriticalRateLimit(), func(c *gin.Context) { c.Status(http.StatusNoContent) })

		const clientIP = "192.0.2.80"
		const remoteAddr = clientIP + ":12345"

		for range 2 {
			assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/usage", remoteAddr).Code)
		}
		usageLimited := performRateLimitRequest(router, "/usage", remoteAddr)
		assert.Equal(t, http.StatusTooManyRequests, usageLimited.Code)
		assert.Equal(t, "43", usageLimited.Header().Get("Retry-After"))
		assert.Empty(t, usageLimited.Body.String())
		assert.False(t, redisServer.Exists(redisIPRateLimitKey("AR", clientIP)))
		assert.False(t, redisServer.Exists(redisIPRateLimitKey("CT", clientIP)))

		for range 2 {
			assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/refresh", remoteAddr).Code)
		}
		refreshLimited := performRateLimitRequest(router, "/refresh", remoteAddr)
		assert.Equal(t, http.StatusTooManyRequests, refreshLimited.Code)
		assert.Equal(t, "41", refreshLimited.Header().Get("Retry-After"))
		assert.Empty(t, refreshLimited.Body.String())
		assert.False(t, redisServer.Exists(redisIPRateLimitKey("CT", clientIP)))

		assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/critical", remoteAddr).Code)
		criticalLimited := performRateLimitRequest(router, "/critical", remoteAddr)
		assert.Equal(t, http.StatusTooManyRequests, criticalLimited.Code)
		assert.Equal(t, "120", criticalLimited.Header().Get("Retry-After"))
		assert.Empty(t, criticalLimited.Body.String())

		tuCount, err := redisServer.Get(redisIPRateLimitKey("TU", clientIP))
		require.NoError(t, err)
		assert.Equal(t, "3", tuCount)
		assert.Equal(t, 43*time.Second, redisServer.TTL(redisIPRateLimitKey("TU", clientIP)))

		arCount, err := redisServer.Get(redisIPRateLimitKey("AR", clientIP))
		require.NoError(t, err)
		assert.Equal(t, "3", arCount)
		assert.Equal(t, 41*time.Second, redisServer.TTL(redisIPRateLimitKey("AR", clientIP)))

		ctCount, err := redisServer.Get(redisIPRateLimitKey("CT", clientIP))
		require.NoError(t, err)
		assert.Equal(t, "2", ctCount)
		assert.Equal(t, 120*time.Second, redisServer.TTL(redisIPRateLimitKey("CT", clientIP)))

		// Verify exhausting AR also leaves TU and CT untouched on an independent IP.
		const otherIP = "192.0.2.81"
		const otherAddr = otherIP + ":12345"
		for range 2 {
			assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/refresh", otherAddr).Code)
		}
		assert.Equal(t, http.StatusTooManyRequests, performRateLimitRequest(router, "/refresh", otherAddr).Code)
		for range 2 {
			assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/usage", otherAddr).Code)
		}
		assert.Equal(t, http.StatusTooManyRequests, performRateLimitRequest(router, "/usage", otherAddr).Code)
		assert.False(t, redisServer.Exists(redisIPRateLimitKey("CT", otherIP)))
	})

	t.Run("enable and disable toggles", func(t *testing.T) {
		redisServer, _ := useRateLimitMiniRedis(t)
		common.CriticalRateLimitEnable, common.CriticalRateLimitNum, common.CriticalRateLimitDuration = true, 1, 120
		common.AuthRefreshRateLimitEnable, common.AuthRefreshRateLimitNum, common.AuthRefreshRateLimitDuration = false, 1, 41
		common.TokenUsageRateLimitEnable, common.TokenUsageRateLimitNum, common.TokenUsageRateLimitDuration = false, 1, 43

		router := gin.New()
		require.NoError(t, router.SetTrustedProxies(nil))
		router.GET("/usage", TokenUsageRateLimit(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
		router.GET("/refresh", AuthRefreshRateLimit(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
		router.GET("/critical", CriticalRateLimit(), func(c *gin.Context) { c.Status(http.StatusNoContent) })

		const clientIP = "192.0.2.82"
		const remoteAddr = clientIP + ":12345"

		for range 4 {
			assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/usage", remoteAddr).Code)
			assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/refresh", remoteAddr).Code)
		}
		assert.False(t, redisServer.Exists(redisIPRateLimitKey("TU", clientIP)))
		assert.False(t, redisServer.Exists(redisIPRateLimitKey("AR", clientIP)))

		assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/critical", remoteAddr).Code)
		assert.Equal(t, http.StatusTooManyRequests, performRateLimitRequest(router, "/critical", remoteAddr).Code)
		assert.True(t, redisServer.Exists(redisIPRateLimitKey("CT", clientIP)))
	})

	t.Run("fail closed on redis error", func(t *testing.T) {
		_, redisClient := useRateLimitMiniRedis(t)
		require.NoError(t, redisClient.Close())

		common.AuthRefreshRateLimitEnable, common.AuthRefreshRateLimitNum, common.AuthRefreshRateLimitDuration = true, 2, 41
		common.TokenUsageRateLimitEnable, common.TokenUsageRateLimitNum, common.TokenUsageRateLimitDuration = true, 2, 43

		handlerCalled := false
		router := gin.New()
		require.NoError(t, router.SetTrustedProxies(nil))
		router.GET("/refresh", AuthRefreshRateLimit(), func(c *gin.Context) {
			handlerCalled = true
			c.Status(http.StatusNoContent)
		})
		router.GET("/usage", TokenUsageRateLimit(), func(c *gin.Context) {
			handlerCalled = true
			c.Status(http.StatusNoContent)
		})

		refreshResp := performRateLimitRequest(router, "/refresh", "192.0.2.83:12345")
		assert.Equal(t, http.StatusInternalServerError, refreshResp.Code)
		assert.Empty(t, refreshResp.Body.String())

		usageResp := performRateLimitRequest(router, "/usage", "192.0.2.83:12345")
		assert.Equal(t, http.StatusInternalServerError, usageResp.Code)
		assert.Empty(t, usageResp.Body.String())

		assert.False(t, handlerCalled)
	})

	t.Run("isolated in-memory buckets", func(t *testing.T) {
		previousRedisEnabled := common.RedisEnabled
		t.Cleanup(func() {
			common.RedisEnabled = previousRedisEnabled
		})
		common.RedisEnabled = false
		common.CriticalRateLimitEnable, common.CriticalRateLimitNum, common.CriticalRateLimitDuration = true, 1, 120
		common.AuthRefreshRateLimitEnable, common.AuthRefreshRateLimitNum, common.AuthRefreshRateLimitDuration = true, 2, 41
		common.TokenUsageRateLimitEnable, common.TokenUsageRateLimitNum, common.TokenUsageRateLimitDuration = true, 2, 43

		router := gin.New()
		require.NoError(t, router.SetTrustedProxies(nil))
		router.GET("/usage", TokenUsageRateLimit(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
		router.GET("/refresh", AuthRefreshRateLimit(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
		router.GET("/critical", CriticalRateLimit(), func(c *gin.Context) { c.Status(http.StatusNoContent) })

		remoteAddr := fmt.Sprintf("[2001:db8::%x]:12345", inMemoryRateLimitTestIPSeq.Add(1))

		for range 2 {
			assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/usage", remoteAddr).Code)
		}
		usageLimited := performRateLimitRequest(router, "/usage", remoteAddr)
		assert.Equal(t, http.StatusTooManyRequests, usageLimited.Code)
		assert.Equal(t, "43", usageLimited.Header().Get("Retry-After"))
		assert.Empty(t, usageLimited.Body.String())

		for range 2 {
			assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/refresh", remoteAddr).Code)
		}
		refreshLimited := performRateLimitRequest(router, "/refresh", remoteAddr)
		assert.Equal(t, http.StatusTooManyRequests, refreshLimited.Code)
		assert.Equal(t, "41", refreshLimited.Header().Get("Retry-After"))
		assert.Empty(t, refreshLimited.Body.String())

		assert.Equal(t, http.StatusNoContent, performRateLimitRequest(router, "/critical", remoteAddr).Code)
		criticalLimited := performRateLimitRequest(router, "/critical", remoteAddr)
		assert.Equal(t, http.StatusTooManyRequests, criticalLimited.Code)
		assert.Equal(t, "120", criticalLimited.Header().Get("Retry-After"))
		assert.Empty(t, criticalLimited.Body.String())
	})
}
