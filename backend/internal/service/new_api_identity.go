package service

import "context"

// NewAPIIdentity is attribution supplied by a verified New API relay.
// It must never participate in local authorization, billing or deduplication.
type NewAPIIdentity struct {
	NewAPIUserID    *int64  `json:"new_api_user_id,omitempty"`
	NewAPITokenID   *int64  `json:"new_api_token_id,omitempty"`
	NewAPIRequestID *string `json:"new_api_request_id,omitempty"`
}

type newAPIIdentityKey struct{}

func WithNewAPIIdentity(ctx context.Context, identity NewAPIIdentity) context.Context {
	return context.WithValue(ctx, newAPIIdentityKey{}, identity)
}

func NewAPIIdentityFromContext(ctx context.Context) NewAPIIdentity {
	if ctx == nil {
		return NewAPIIdentity{}
	}
	identity, _ := ctx.Value(newAPIIdentityKey{}).(NewAPIIdentity)
	return identity
}
