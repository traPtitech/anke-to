package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	traqAPI "github.com/traPtitech/anke-to/traq"
)

func TestRollOutUsersAndGroupsUsesBatchEndpoints(t *testing.T) {
	t.Parallel()

	aliceID := uuid.NewString()
	bobID := uuid.NewString()
	iconID := uuid.NewString()
	group1UUID := uuid.New()
	group2UUID := uuid.New()
	unknownGroupUUID := uuid.New()
	fallbackMemberID := uuid.NewString()

	var usersCalls, groupsCalls, groupMembersCalls, userByIDCalls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/users":
			usersCalls.Add(1)
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"id":          aliceID,
					"name":        "alice",
					"displayName": "Alice",
					"iconFileId":  iconID,
					"bot":         false,
					"state":       1,
					"updatedAt":   "2026-01-01T00:00:00Z",
				},
				{
					"id":          bobID,
					"name":        "bob",
					"displayName": "Bob",
					"iconFileId":  iconID,
					"bot":         false,
					"state":       1,
					"updatedAt":   "2026-01-01T00:00:00Z",
				},
			})
		case r.URL.Path == "/groups":
			groupsCalls.Add(1)
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"id":          group1UUID.String(),
					"name":        "Group1",
					"description": "",
					"type":        "",
					"icon":        iconID,
					"members": []map[string]any{
						{"id": aliceID, "role": ""},
					},
					"createdAt": "2026-01-01T00:00:00Z",
					"updatedAt": "2026-01-01T00:00:00Z",
					"admins":    []string{aliceID},
				},
				{
					"id":          group2UUID.String(),
					"name":        "Group2",
					"description": "",
					"type":        "",
					"icon":        iconID,
					"members": []map[string]any{
						{"id": bobID, "role": ""},
						{"id": aliceID, "role": ""},
					},
					"createdAt": "2026-01-01T00:00:00Z",
					"updatedAt": "2026-01-01T00:00:00Z",
					"admins":    []string{bobID},
				},
			})
		case strings.HasPrefix(r.URL.Path, "/groups/") && strings.HasSuffix(r.URL.Path, "/members"):
			groupMembersCalls.Add(1)
			if r.URL.Path == "/groups/"+unknownGroupUUID.String()+"/members" {
				_ = json.NewEncoder(w).Encode([]map[string]any{
					{"id": fallbackMemberID, "role": ""},
				})
				return
			}
			http.NotFound(w, r)
		case r.URL.Path == "/users/"+fallbackMemberID:
			userByIDCalls.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"id":          fallbackMemberID,
				"name":        "carol",
				"displayName": "Carol",
				"iconFileId":  iconID,
				"bot":         false,
				"state":       1,
				"updatedAt":   "2026-01-01T00:00:00Z",
			})
		default:
			userByIDCalls.Add(1)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	client := traqAPI.NewTraqAPIClientWithCacheTTL(srv.URL, 5*time.Second)

	resolved, err := rollOutUsersAndGroups(context.Background(), client, []string{"charlie", "alice"}, []uuid.UUID{group1UUID, group2UUID})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"alice", "bob", "charlie"}, resolved)
	assert.Equal(t, int32(1), usersCalls.Load())
	assert.Equal(t, int32(1), groupsCalls.Load())
	assert.Equal(t, int32(0), groupMembersCalls.Load())
	assert.Equal(t, int32(0), userByIDCalls.Load())

	resolvedWithFallback, err := rollOutUsersAndGroups(context.Background(), client, nil, []uuid.UUID{group1UUID, unknownGroupUUID})
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"alice", "carol"}, resolvedWithFallback)
	assert.Equal(t, int32(1), usersCalls.Load())
	assert.Equal(t, int32(1), groupsCalls.Load())
	assert.Equal(t, int32(1), groupMembersCalls.Load())
	assert.Equal(t, int32(1), userByIDCalls.Load())
}
