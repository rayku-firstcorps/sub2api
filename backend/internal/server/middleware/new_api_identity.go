package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const newAPIClockSkew = 60 * time.Second

var (
	newAPIRequestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,64}$`)
	newAPINoncePattern     = regexp.MustCompile(`^[a-f0-9]{32}$`)
)

type newAPIHeaders struct {
	user, token, request, timestamp, nonce, signature string
}

// Drain the relay headers even when disabled. No upstream, request capture or
// other gateway code should receive a reusable signature or external identity.
func takeNewAPIHeaders(header http.Header) (newAPIHeaders, bool, bool) {
	var fields newAPIHeaders
	present, valid := false, true
	for key, values := range header {
		const prefix = "X-NewAPI-"
		if len(key) < len(prefix) || !strings.EqualFold(key[:len(prefix)], prefix) {
			continue
		}
		delete(header, key)
		var dst *string
		switch strings.ToLower(key) {
		case "x-newapi-user-id":
			dst = &fields.user
		case "x-newapi-token-id":
			dst = &fields.token
		case "x-newapi-request-id":
			dst = &fields.request
		case "x-newapi-timestamp":
			dst = &fields.timestamp
		case "x-newapi-nonce":
			dst = &fields.nonce
		case "x-newapi-signature":
			dst = &fields.signature
		default:
			continue
		}
		present = true
		if len(values) != 1 || values[0] == "" || *dst != "" {
			valid = false
			continue
		}
		*dst = values[0]
	}
	return fields, present, valid
}

func (h newAPIHeaders) verify(r *http.Request, secret []byte, now time.Time) (service.NewAPIIdentity, bool) {
	var identity service.NewAPIIdentity
	ts, err := strconv.ParseInt(h.timestamp, 10, 64)
	if err != nil || ts < now.Add(-newAPIClockSkew).Unix() || ts > now.Add(newAPIClockSkew).Unix() ||
		!newAPIRequestIDPattern.MatchString(h.request) || !newAPINoncePattern.MatchString(h.nonce) || len(h.signature) != 2*sha256.Size {
		return identity, false
	}
	uid, err := strconv.ParseInt(h.user, 10, 64)
	if err != nil || uid <= 0 || strconv.FormatInt(uid, 10) != h.user {
		return identity, false
	}
	var tokenID *int64
	if h.token != "" {
		token, err := strconv.ParseInt(h.token, 10, 64)
		if err != nil || token <= 0 || strconv.FormatInt(token, 10) != h.token {
			return identity, false
		}
		tokenID = &token
	}
	signature, err := hex.DecodeString(h.signature)
	if err != nil {
		return identity, false
	}
	payload := strings.Join([]string{
		"newapi-v1", r.Method, r.URL.EscapedPath(), h.timestamp, h.nonce, h.request, h.user, h.token,
	}, "\n")
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(payload))
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return identity, false
	}
	requestID := h.request
	return service.NewAPIIdentity{NewAPIUserID: &uid, NewAPITokenID: tokenID, NewAPIRequestID: &requestID}, true
}

// NewAPIIdentity authenticates optional relay metadata independently of normal
// API key auth. A retry reuses the request ID but signs a fresh nonce.
func NewAPIIdentity(secret string, client *redis.Client) gin.HandlerFunc {
	key := []byte(secret)
	return func(c *gin.Context) {
		fields, present, valid := takeNewAPIHeaders(c.Request.Header)
		if len(key) == 0 || !present {
			c.Next()
			return
		}
		identity, verified := fields.verify(c.Request, key, time.Now())
		if !valid || !verified {
			AbortWithError(c, http.StatusUnauthorized, "INVALID_NEW_API_IDENTITY", "Invalid New API identity")
			return
		}
		if client == nil {
			AbortWithError(c, http.StatusServiceUnavailable, "NEW_API_IDENTITY_UNAVAILABLE", "New API identity verification unavailable")
			return
		}
		ctx := c.Request.Context()
		// Cover the entire time window including positive clock skew and timestamp rounding.
		fresh, err := client.SetNX(ctx, "newapi:nonce:"+fields.nonce, "1", 2*newAPIClockSkew+time.Second).Result()
		if err != nil {
			AbortWithError(c, http.StatusServiceUnavailable, "NEW_API_IDENTITY_UNAVAILABLE", "New API identity verification unavailable")
			return
		}
		if !fresh {
			AbortWithError(c, http.StatusUnauthorized, "INVALID_NEW_API_IDENTITY", "Invalid New API identity")
			return
		}
		c.Request = c.Request.WithContext(service.WithNewAPIIdentity(ctx, identity))
		c.Next()
	}
}
