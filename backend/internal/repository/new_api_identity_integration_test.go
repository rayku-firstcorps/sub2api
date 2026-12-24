//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestNewAPIIdentityLogRoundTrip(t *testing.T) {
	ctx := context.Background()
	tx := testEntTx(t)
	client := tx.Client()
	user := mustCreateUser(t, client, &service.User{Email: uuid.NewString() + "@example.com"})
	key := mustCreateApiKey(t, client, &service.APIKey{UserID: user.ID, Key: "sk-" + uuid.NewString(), Name: "relay"})
	account := mustCreateAccount(t, client, &service.Account{Name: uuid.NewString()})
	uid, token, request := int64(91337), int64(7321), uuid.NewString()
	identity := service.NewAPIIdentity{NewAPIUserID: &uid, NewAPITokenID: &token, NewAPIRequestID: &request}
	repo := newUsageLogRepositoryWithSQL(client, tx)
	localID := "client:" + uuid.NewString()
	usage := &service.UsageLog{
		UserID: user.ID, APIKeyID: key.ID, AccountID: account.ID, Model: "test",
		RequestID: localID, NewAPIIdentity: identity, CreatedAt: time.Now(),
	}
	inserted, err := repo.Create(ctx, usage)
	require.NoError(t, err)
	require.True(t, inserted)
	saved, err := repo.GetByID(ctx, usage.ID)
	require.NoError(t, err)
	require.Equal(t, identity, saved.NewAPIIdentity)
	require.Equal(t, user.ID, saved.UserID)
	require.Equal(t, localID, saved.RequestID)
	page := pagination.PaginationParams{Page: 1, PageSize: 10}
	filter := UsageLogFilters{NewAPIUserID: uid, NewAPIRequestID: request}
	logs, _, err := repo.ListWithFilters(ctx, page, filter)
	require.NoError(t, err)
	require.Len(t, logs, 1)
	require.Equal(t, identity, logs[0].NewAPIIdentity)
	filter.NewAPIUserID++
	logs, _, err = repo.ListWithFilters(ctx, page, filter)
	require.NoError(t, err)
	require.Empty(t, logs)
	filter = UsageLogFilters{NewAPIRequestID: localID}
	logs, _, err = repo.ListWithFilters(ctx, page, filter)
	require.NoError(t, err)
	require.Empty(t, logs)

	t.Cleanup(func() {
		_, err := integrationDB.ExecContext(ctx, "DELETE FROM ops_error_logs WHERE new_api_request_id = $1", request)
		require.NoError(t, err)
		_, err = integrationDB.ExecContext(ctx, "DELETE FROM keyword_filter_logs WHERE new_api_request_id = $1", request)
		require.NoError(t, err)
	})
	ops := NewOpsRepository(integrationDB)
	id, err := ops.InsertErrorLog(ctx, &service.OpsInsertErrorLogInput{
		RequestID: localID, NewAPIIdentity: identity, ErrorPhase: "request", ErrorType: "bad_request",
		StatusCode: 400, Severity: "P2", CreatedAt: time.Now(), Platform: "openai", Model: "test",
	})
	require.NoError(t, err)
	detail, err := ops.GetErrorLogByID(ctx, id)
	require.NoError(t, err)
	require.Equal(t, identity, detail.NewAPIIdentity)
	result, err := ops.ListErrorLogs(ctx, &service.OpsErrorLogFilter{Query: request, Page: 1, PageSize: 10})
	require.NoError(t, err)
	require.Len(t, result.Errors, 1)
	require.Equal(t, identity, result.Errors[0].NewAPIIdentity)

	keywords := NewKeywordFilterRepository(integrationDB)
	err = keywords.CreateLog(ctx, &service.KeywordFilterLog{RequestID: localID, NewAPIIdentity: identity, BlockStatus: 403})
	require.NoError(t, err)
	rows, _, err := keywords.ListLogs(ctx, service.KeywordFilterLogFilter{Search: request})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, identity, rows[0].NewAPIIdentity)
	require.Equal(t, localID, rows[0].RequestID)
}
