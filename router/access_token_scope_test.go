package router

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/service/authz"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/go-redis/redis/v8"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// accessTokenExemptRoutes are /api routes that never reach dashboard
// authentication, so a personal access token has no rule to satisfy there.
var accessTokenExemptRoutes = []string{
	// Anonymous pages and setup.
	"GET /api/setup",
	"POST /api/setup",
	"GET /api/status",
	"GET /api/uptime/status",
	"GET /api/notice",
	"GET /api/holiday_calendar",
	"GET /api/user-agreement",
	"GET /api/privacy-policy",
	"GET /api/about",
	"GET /api/home_page_content",
	"GET /api/ratio_config",
	"GET /api/user/groups",

	// Anonymous account entry points.
	"GET /api/verification",
	"GET /api/reset_password",
	"POST /api/user/reset",
	"POST /api/user/register",
	"GET /api/user/login/encryption-key",
	"POST /api/user/login",
	"POST /api/user/login/2fa",
	"POST /api/user/login/verify",
	"POST /api/user/login/passkey/begin",
	"POST /api/user/login/passkey/finish",
	"POST /api/user/passkey/login/begin",
	"POST /api/user/passkey/login/finish",
	"GET /api/oauth/wechat",
	"GET /api/oauth/telegram/login",
	"GET /api/oauth/telegram/bind/:flow_token",

	// Browser session cookie endpoints.
	"POST /api/user/auth/refresh",
	"POST /api/user/auth/logout",

	// Payment callbacks.
	"POST /api/stripe/webhook",
	"POST /api/creem/webhook",
	"POST /api/waffo/webhook",
	"POST /api/waffo-pancake/webhook/:env",
	"GET /api/user/epay/notify",
	"POST /api/user/epay/notify",
	"GET /api/subscription/epay/notify",
	"POST /api/subscription/epay/notify",
	"GET /api/subscription/epay/return",
	"POST /api/subscription/epay/return",

	// API key authentication (TokenAuthReadOnly).
	"GET /api/usage/token/",
	"GET /api/log/token",
}

// accessTokenHelperRoutes are declared through handlePermissionRoute outside
// channelPermissionRoutes.
var accessTokenHelperRoutes = map[string]authz.Permission{
	"GET /api/task_plugin_options": authz.TaskPluginBind,
	"GET /api/audit":               authz.AuditRead,
}

func newAccessTokenScopeTestEngine(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	engine := gin.New()
	// A permission route that is also in the static table panics here.
	require.NotPanics(t, func() {
		SetApiRouter(engine)
		SetDashboardRouter(engine)
		SetRelayRouter(engine)
		SetTaskPluginProtocolRouter(engine)
		SetVideoRouter(engine)
		SetTaskRouter(engine)
	})
	return engine
}

func TestAccessTokenRouteRulesCoverEveryDashboardRoute(t *testing.T) {
	engine := newAccessTokenScopeTestEngine(t)
	exempt := map[string]bool{}
	for _, key := range accessTokenExemptRoutes {
		exempt[key] = true
	}
	registered := map[string]bool{}
	panel := map[string]bool{}
	for _, route := range engine.Routes() {
		if !strings.HasPrefix(route.Path, "/api/") && !strings.HasPrefix(route.Path, "/pg/") {
			continue
		}
		key := route.Method + " " + route.Path
		registered[key] = true
		if !exempt[key] {
			panel[key] = true
		}
	}
	for _, key := range accessTokenExemptRoutes {
		assert.True(t, registered[key], "exempt route %s is no longer registered", key)
	}

	declared := map[string]int{}
	for _, key := range middleware.AccessTokenRouteRuleKeys() {
		declared[key]++
	}
	for key := range panel {
		assert.Equal(t, 1, declared[key], "panel route %s must be declared exactly once", key)
	}
	for key := range declared {
		assert.True(t, panel[key], "declared route %s is not a registered panel route", key)
	}

	permissionRoutes := map[string]authz.Permission{}
	for _, route := range channelPermissionRoutes {
		permissionRoutes[route.method+" "+joinPaths("/api/channel", route.path)] = route.permission
	}
	for key, permission := range accessTokenHelperRoutes {
		permissionRoutes[key] = permission
	}
	for key, permission := range permissionRoutes {
		rule, ok := middleware.AccessTokenRouteRule(key)
		require.True(t, ok, key)
		assert.Equal(t, "scope", rule.Kind(), key)
		assert.Equal(t, service.AccessTokenScopeOf(permission), rule.Scope(), key)
	}
}

func TestDashboardPerfMetricsRequiresAdminReadAccess(t *testing.T) {
	setupRelayRouterTestDB(t)
	require.NoError(t, model.DB.AutoMigrate(&model.UserAccessToken{}, &model.AuditLog{}, &model.PerfMetric{}))
	engine := gin.New()
	SetApiRouter(engine)
	for _, tc := range []struct {
		name, scope string
		role, want  int
	}{
		{"guest", "", 0, http.StatusUnauthorized},
		{"member", "log:read", common.RoleCommonUser, http.StatusForbidden},
		{"admin-profile", "profile:read", common.RoleAdminUser, http.StatusForbidden},
		{"admin-log", "log:read", common.RoleAdminUser, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/data/perf-metrics/summary", nil)
			if tc.role != 0 {
				user := model.User{Username: tc.name, AffCode: tc.name, Role: tc.role, Group: "default", Status: common.UserStatusEnabled}
				require.NoError(t, model.DB.Create(&user).Error)
				suffix, err := common.GenerateRandomCharsKey(43)
				require.NoError(t, err)
				raw := model.AccessTokenPrefix + suffix
				token := model.UserAccessToken{Name: tc.name, TokenHash: model.AccessTokenFingerprint(raw), TokenHint: model.AccessTokenHint(raw)}
				require.NoError(t, token.SetScopes([]string{tc.scope}))
				require.NoError(t, model.CreateUserAccessToken(user.Id, &token, service.AccessTokenMaxPerUser))
				req.Header.Set("Authorization", "Bearer "+raw)
			}
			recorder := httptest.NewRecorder()
			engine.ServeHTTP(recorder, req)
			assert.Equal(t, tc.want, recorder.Code)
			assert.Contains(t, recorder.Header().Get("Cache-Control"), "no-store")
		})
	}
}

func TestAccessTokenCatalogCoversEveryPermission(t *testing.T) {
	catalog := service.AccessTokenCatalog(1, common.RoleRootUser)
	scopes := map[string]bool{}
	resources := map[string]int{}
	for _, group := range catalog {
		for _, resource := range group.Resources {
			resources[resource.Resource]++
			for _, action := range resource.Actions {
				scopes[resource.Resource+":"+action.Action] = true
			}
		}
	}
	for _, permission := range authz.AllPermissions() {
		assert.True(t, scopes[service.AccessTokenScopeOf(permission)], "root catalog lacks %s", service.AccessTokenScopeOf(permission))
	}
	for resource, count := range resources {
		assert.Equal(t, 1, count, "resource %s appears in more than one catalog entry", resource)
	}
}

func TestAccessTokenVerificationScopesAreAllListed(t *testing.T) {
	files, err := filepath.Glob("../service/*.go")
	require.NoError(t, err)
	fileSet := token.NewFileSet()
	var scopes []string
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(fileSet, file, nil, 0)
		require.NoError(t, err)
		for _, declaration := range parsed.Decls {
			general, ok := declaration.(*ast.GenDecl)
			if !ok || general.Tok != token.CONST {
				continue
			}
			for _, spec := range general.Specs {
				value := spec.(*ast.ValueSpec)
				for i, name := range value.Names {
					if !strings.HasPrefix(name.Name, "VerificationScope") || i >= len(value.Values) {
						continue
					}
					literal, ok := value.Values[i].(*ast.BasicLit)
					require.True(t, ok, name.Name)
					scope, err := strconv.Unquote(literal.Value)
					require.NoError(t, err)
					scopes = append(scopes, scope)
				}
			}
		}
	}
	require.NotEmpty(t, scopes)
	for _, scope := range scopes {
		_, listed := service.AccessTokenVerificationScope(scope)
		assert.True(t, listed, "verification scope %s has no access token rule", scope)
	}
}

func TestApiRouterIsolatesAuthRefreshAndTokenUsageFromCriticalRateLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)

	previousRedisEnabled, previousRedisClient := common.RedisEnabled, common.RDB
	previousGlobalAPIEnable := common.GlobalApiRateLimitEnable
	previousCriticalEnable, previousCriticalNum, previousCriticalDuration := common.CriticalRateLimitEnable, common.CriticalRateLimitNum, common.CriticalRateLimitDuration
	previousAuthRefreshEnable, previousAuthRefreshNum, previousAuthRefreshDuration := common.AuthRefreshRateLimitEnable, common.AuthRefreshRateLimitNum, common.AuthRefreshRateLimitDuration
	previousTokenUsageEnable, previousTokenUsageNum, previousTokenUsageDuration := common.TokenUsageRateLimitEnable, common.TokenUsageRateLimitNum, common.TokenUsageRateLimitDuration
	previousSessionCookieSecure := common.SessionCookieSecure
	previousTurnstileEnabled := common.TurnstileCheckEnabled
	previousPasswordLoginEnabled := common.PasswordLoginEnabled

	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	require.NoError(t, redisClient.Ping(context.Background()).Err())

	t.Cleanup(func() {
		_ = redisClient.Close()
		common.RedisEnabled, common.RDB = previousRedisEnabled, previousRedisClient
		common.GlobalApiRateLimitEnable = previousGlobalAPIEnable
		common.CriticalRateLimitEnable, common.CriticalRateLimitNum, common.CriticalRateLimitDuration = previousCriticalEnable, previousCriticalNum, previousCriticalDuration
		common.AuthRefreshRateLimitEnable, common.AuthRefreshRateLimitNum, common.AuthRefreshRateLimitDuration = previousAuthRefreshEnable, previousAuthRefreshNum, previousAuthRefreshDuration
		common.TokenUsageRateLimitEnable, common.TokenUsageRateLimitNum, common.TokenUsageRateLimitDuration = previousTokenUsageEnable, previousTokenUsageNum, previousTokenUsageDuration
		common.SessionCookieSecure = previousSessionCookieSecure
		common.TurnstileCheckEnabled = previousTurnstileEnabled
		common.PasswordLoginEnabled = previousPasswordLoginEnabled
	})

	common.RedisEnabled = true
	common.RDB = redisClient
	common.GlobalApiRateLimitEnable = false
	common.CriticalRateLimitEnable, common.CriticalRateLimitNum, common.CriticalRateLimitDuration = true, 1, 120
	common.AuthRefreshRateLimitEnable, common.AuthRefreshRateLimitNum, common.AuthRefreshRateLimitDuration = true, 2, 41
	common.TokenUsageRateLimitEnable, common.TokenUsageRateLimitNum, common.TokenUsageRateLimitDuration = true, 2, 43
	common.SessionCookieSecure = false
	common.TurnstileCheckEnabled = false
	common.PasswordLoginEnabled = true

	engine := gin.New()
	require.NoError(t, engine.SetTrustedProxies(nil))
	SetApiRouter(engine)

	const (
		clientIP   = "192.0.2.90"
		remoteAddr = clientIP + ":12345"
		tuKey      = "rateLimit:v2:ip:TU:" + clientIP
		arKey      = "rateLimit:v2:ip:AR:" + clientIP
		ctKey      = "rateLimit:v2:ip:CT:" + clientIP
	)

	send := func(method, path, body, addr string, headers map[string]string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.RemoteAddr = addr
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		engine.ServeHTTP(recorder, req)
		return recorder
	}

	// Exhaust GET /api/usage/token/ (TU bucket); TokenAuthReadOnly stays enforced.
	for range 2 {
		resp := send(http.MethodGet, "/api/usage/token/", "", remoteAddr, nil)
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
	}
	usageLimited := send(http.MethodGet, "/api/usage/token/", "", remoteAddr, nil)
	assert.Equal(t, http.StatusTooManyRequests, usageLimited.Code)
	assert.Equal(t, "43", usageLimited.Header().Get("Retry-After"))
	assert.Empty(t, usageLimited.Body.String())

	tuCount, err := redisServer.Get(tuKey)
	require.NoError(t, err)
	assert.Equal(t, "3", tuCount)
	assert.False(t, redisServer.Exists(arKey))
	assert.False(t, redisServer.Exists(ctKey))

	// POST /api/user/auth/refresh uses independent AR bucket and keeps DisableCache.
	for range 2 {
		resp := send(http.MethodPost, "/api/user/auth/refresh", "", remoteAddr, nil)
		assert.Equal(t, http.StatusUnauthorized, resp.Code)
		assert.Contains(t, resp.Header().Get("Cache-Control"), "no-store")
	}
	refreshLimited := send(http.MethodPost, "/api/user/auth/refresh", "", remoteAddr, nil)
	assert.Equal(t, http.StatusTooManyRequests, refreshLimited.Code)
	assert.Equal(t, "41", refreshLimited.Header().Get("Retry-After"))
	assert.Empty(t, refreshLimited.Body.String())

	arCount, err := redisServer.Get(arKey)
	require.NoError(t, err)
	assert.Equal(t, "3", arCount)
	assert.False(t, redisServer.Exists(ctKey))

	// POST /api/user/login remains on CT bucket (brute-force protection intact).
	loginAllowed := send(http.MethodPost, "/api/user/login", `{}`, remoteAddr, map[string]string{
		"Content-Type": "application/json",
	})
	assert.Equal(t, http.StatusOK, loginAllowed.Code)
	assert.Contains(t, loginAllowed.Header().Get("Cache-Control"), "no-store")

	loginLimited := send(http.MethodPost, "/api/user/login", `{}`, remoteAddr, map[string]string{
		"Content-Type": "application/json",
	})
	assert.Equal(t, http.StatusTooManyRequests, loginLimited.Code)
	assert.Equal(t, "120", loginLimited.Header().Get("Retry-After"))
	assert.Empty(t, loginLimited.Body.String())

	ctCount, err := redisServer.Get(ctKey)
	require.NoError(t, err)
	assert.Equal(t, "2", ctCount)

	// SessionCookieOriginGuard stays ahead of AuthRefreshRateLimit on /api/user/auth/refresh.
	common.SessionCookieSecure = true
	forbiddenResp := send(http.MethodPost, "/api/user/auth/refresh", "", "192.0.2.91:12345", map[string]string{
		"Origin": "https://evil.example",
	})
	assert.Equal(t, http.StatusForbidden, forbiddenResp.Code)
	assert.False(t, redisServer.Exists("rateLimit:v2:ip:AR:192.0.2.91"))
}
