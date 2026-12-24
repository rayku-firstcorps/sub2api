package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestNewAPIIdentity(t *testing.T) {
	const secret = "1234567890abcdef1234567890abcdef"
	const path = "/v1/responses"
	const nonce = "00112233445566778899aabbccddeeff"
	const requestID = "20261224123456000000000abcd1234ZXCVbhxw"
	db := miniredis.RunT(t)
	cache := redis.NewClient(&redis.Options{Addr: db.Addr()})
	t.Cleanup(func() { _ = cache.Close() })
	signed := func(uid, token, n string, offset time.Duration) http.Header {
		ts := strconv.FormatInt(time.Now().Add(offset).Unix(), 10)
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte("newapi-v1\nPOST\n/v1/responses\n" + ts + "\n" + n + "\n" + requestID + "\n" + uid + "\n" + token))
		header := make(http.Header)
		header.Set("X-NewAPI-User-ID", uid)
		if token != "" {
			header.Set("X-NewAPI-Token-ID", token)
		}
		header.Set("X-NewAPI-Request-ID", requestID)
		header.Set("X-NewAPI-Timestamp", ts)
		header.Set("X-NewAPI-Nonce", n)
		header.Set("X-NewAPI-Signature", hex.EncodeToString(mac.Sum(nil)))
		return header
	}
	run := func(key string, cache *redis.Client, headers http.Header, url string, want int) service.NewAPIIdentity {
		t.Helper()
		r := gin.New()
		r.Use(ClientRequestID(), NewAPIIdentity(key, cache))
		var got service.NewAPIIdentity
		r.POST("/*path", func(c *gin.Context) {
			got = service.NewAPIIdentityFromContext(c.Request.Context())
			require.Equal(t, "Bearer local-key", c.GetHeader("Authorization"))
			c.Status(http.StatusOK)
		})
		req := httptest.NewRequest(http.MethodPost, url, nil)
		req.Header = headers.Clone()
		req.Header.Set("Authorization", "Bearer local-key")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		require.Equal(t, want, w.Code)
		require.NotEqual(t, requestID, w.Header().Get(clientRequestIDHeader))
		for name := range req.Header {
			require.False(t, strings.HasPrefix(strings.ToLower(name), "x-newapi-"))
		}
		return got
	}

	valid := signed("123", "456", nonce, 0)
	require.Empty(t, run("", nil, valid, path, 200))
	require.Empty(t, run(secret, cache, http.Header{}, path, 200))
	require.Empty(t, run(secret, cache, http.Header{"X-Newapi-User-Id": {"123"}}, path, 401))
	require.Empty(t, run(secret, nil, valid, path, 503))
	for _, bad := range []http.Header{
		signed("0", "456", nonce, 0), signed("-1", "456", nonce, 0),
		signed("123", "-2", nonce, 0), signed("123", "456", "short", 0),
		signed("123", "456", nonce, -2*time.Minute), signed("123", "456", nonce, 2*time.Minute),
	} {
		require.Empty(t, run(secret, cache, bad, path, 401))
	}
	tampered := valid.Clone()
	tampered.Set("X-NewAPI-User-ID", "999")
	require.Empty(t, run(secret, cache, tampered, path, 401))
	duplicate := valid.Clone()
	duplicate.Add("X-NewAPI-User-ID", "123")
	require.Empty(t, run(secret, cache, duplicate, path, 401))
	require.Empty(t, run(secret, cache, valid, "/v1/messages", 401))
	require.Empty(t, db.Keys(), "invalid headers must not reserve nonces")
	id := run(secret, cache, valid, path, 200)
	require.EqualValues(t, 123, *id.NewAPIUserID)
	require.EqualValues(t, 456, *id.NewAPITokenID)
	require.Equal(t, requestID, *id.NewAPIRequestID)
	require.Empty(t, run(secret, cache, valid, path, 401))
	retry := run(secret, cache, signed("123", "", strings.Repeat("a", 32), 0), path, 200)
	require.Nil(t, retry.NewAPITokenID)
	require.Equal(t, requestID, *retry.NewAPIRequestID)
}
