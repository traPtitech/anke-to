package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
	openapi_types "github.com/oapi-codegen/runtime/types"
	"github.com/traPtitech/anke-to/openapi"
	traqAPI "github.com/traPtitech/anke-to/traq"
	traq "github.com/traPtitech/go-traq"
	"golang.org/x/sync/singleflight"
)

type cachedTraqJSON struct {
	body      []byte
	expiresAt time.Time
}

type traqResponseCache struct {
	mu      sync.RWMutex
	entries map[string]cachedTraqJSON
	sf      singleflight.Group
}

func newTraqResponseCache() *traqResponseCache {
	return &traqResponseCache{
		entries: make(map[string]cachedTraqJSON),
	}
}

func (c *traqResponseCache) get(key string, now time.Time) ([]byte, bool) {
	c.mu.RLock()
	entry, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok || !now.Before(entry.expiresAt) {
		return nil, false
	}
	return entry.body, true
}

func (c *traqResponseCache) set(key string, body []byte, expiresAt time.Time) {
	if !expiresAt.After(time.Now()) {
		return
	}
	c.mu.Lock()
	// メッセージやファイルのキーは増え続けるので、期限切れをここで捨てる
	maps.DeleteFunc(c.entries, func(_ string, entry cachedTraqJSON) bool {
		return !time.Now().Before(entry.expiresAt)
	})
	c.entries[key] = cachedTraqJSON{
		body:      body,
		expiresAt: expiresAt,
	}
	c.mu.Unlock()
}

func (h Handler) serveCachedTraqJSON(ctx *echo.Context, key string, fetch func(context.Context) (any, error)) error {
	cache := h.traqCache
	ttl := h.TraqClient.CacheTTL()
	if cache == nil || ttl <= 0 {
		data, err := fetch(ctx.Request().Context())
		if err != nil {
			return err
		}
		return ctx.JSON(http.StatusOK, data)
	}

	if body, ok := cache.get(key, time.Now()); ok {
		return ctx.JSONBlob(http.StatusOK, body)
	}

	ch := cache.sf.DoChan(key, func() (any, error) {
		if body, ok := cache.get(key, time.Now()); ok {
			return body, nil
		}

		fetchCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		var expiresAt time.Time
		fetchCtx = traqAPI.WithCacheExpiryRecorder(fetchCtx, &expiresAt)

		data, err := fetch(fetchCtx)
		if err != nil {
			return nil, err
		}

		body, err := json.Marshal(data)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal traq %s: %w", key, err)
		}

		if expiresAt.IsZero() {
			expiresAt = time.Now().Add(ttl)
		}
		cache.set(key, body, expiresAt)
		return body, nil
	})

	select {
	case <-ctx.Request().Context().Done():
		return ctx.Request().Context().Err()
	case res := <-ch:
		if res.Err != nil {
			if !errors.Is(res.Err, traqAPI.ErrNotFound) {
				ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get traq data", "key", key, "error", res.Err)
			}
			return res.Err
		}
		return ctx.JSONBlob(http.StatusOK, res.Val.([]byte))
	}
}

// (GET /traq/users)
func (h Handler) GetTraqUsers(ctx *echo.Context) error {
	return h.serveCachedTraqJSON(ctx, "users", func(fetchCtx context.Context) (any, error) {
		users, err := h.TraqClient.GetUsers(fetchCtx)
		if err != nil {
			return nil, echo.NewHTTPError(http.StatusInternalServerError, "failed to get traq users").Wrap(err)
		}

		traqUsers := make(openapi.TraqUsers, 0, len(users))
		for _, user := range users {
			userUUID, err := parseOpenAPIUUID(user.Id)
			if err != nil {
				return nil, echo.NewHTTPError(http.StatusInternalServerError, "invalid traq user uuid").Wrap(err)
			}

			userIconFileUUID, err := parseOpenAPIUUID(user.IconFileId)
			if err != nil {
				return nil, echo.NewHTTPError(http.StatusInternalServerError, "invalid user icon file uuid").Wrap(err)
			}

			traqUsers = append(traqUsers, openapi.TraqUser{
				DisplayName: &user.DisplayName,
				IconFileId:  userIconFileUUID,
				Id:          userUUID,
				IsBot:       user.Bot,
				Name:        user.Name,
			})
		}

		return traqUsers, nil
	})
}

// (GET /traq/users/me)
func (h Handler) GetTraqUsersMe(ctx *echo.Context) error {
	userID, err := h.Middleware.GetUserID(ctx)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get userID", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get userID").Wrap(err)
	}

	users, err := h.TraqClient.GetUsersByName(ctx.Request().Context(), userID)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "failed to get traq user by name", "error", err)
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to get traq user by name").Wrap(err)
	}
	if len(users) == 0 {
		return echo.NewHTTPError(http.StatusNotFound, "traq user not found")
	}

	// 最初のユーザーを使用（GetUsersByNameは名前でフィルタリング済み）
	user := users[0]
	userUUID, err := parseOpenAPIUUID(user.Id)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "invalid user uuid", "id", user.Id)
		return echo.NewHTTPError(http.StatusInternalServerError, "invalid user uuid").Wrap(err)
	}

	userIconFileUUID, err := parseOpenAPIUUID(user.IconFileId)
	if err != nil {
		ctx.Logger().ErrorContext(ctx.Request().Context(), "invalid user icon file uuid", "id", user.IconFileId)
		return echo.NewHTTPError(http.StatusInternalServerError, "invalid user icon file uuid").Wrap(err)
	}

	return ctx.JSON(http.StatusOK, openapi.TraqUser{
		DisplayName: &user.DisplayName,
		IconFileId:  userIconFileUUID,
		Id:          userUUID,
		IsBot:       user.Bot,
		Name:        user.Name,
	})
}

// (GET /traq/groups)
func (h Handler) GetTraqGroups(ctx *echo.Context) error {
	return h.serveCachedTraqJSON(ctx, "groups", func(fetchCtx context.Context) (any, error) {
		groups, err := h.TraqClient.GetGroups(fetchCtx)
		if err != nil {
			return nil, echo.NewHTTPError(http.StatusInternalServerError, "failed to get traq groups").Wrap(err)
		}

		traqGroups := make(openapi.TraqGroups, 0, len(groups))
		for _, group := range groups {
			groupUUID, err := parseOpenAPIUUID(group.Id)
			if err != nil {
				return nil, echo.NewHTTPError(http.StatusInternalServerError, "invalid traq group uuid").Wrap(err)
			}

			groupMembers := make(openapi.TraqUserGroupMembers, 0, len(group.Members))
			for _, member := range group.Members {
				memberUUID, err := parseOpenAPIUUID(member.Id)
				if err != nil {
					return nil, echo.NewHTTPError(http.StatusInternalServerError, "invalid traq group member uuid").Wrap(err)
				}

				groupMembers = append(groupMembers, openapi.TraqUserGroupMember{
					Id:   memberUUID,
					Role: member.Role,
				})
			}

			traqGroups = append(traqGroups, openapi.TraqGroup{
				Id:      groupUUID,
				Members: groupMembers,
				Name:    group.Name,
			})
		}

		return traqGroups, nil
	})
}

// (GET /traq/stamps)
func (h Handler) GetTraqStamps(ctx *echo.Context) error {
	return h.serveCachedTraqJSON(ctx, "stamps", func(fetchCtx context.Context) (any, error) {
		stamps, err := h.TraqClient.GetStamps(fetchCtx)
		if err != nil {
			return nil, echo.NewHTTPError(http.StatusInternalServerError, "failed to get traq stamps").Wrap(err)
		}

		traqStamps := make(openapi.TraqStamps, 0, len(stamps))
		for _, stamp := range stamps {
			stampUUID, err := parseOpenAPIUUID(stamp.Id)
			if err != nil {
				return nil, echo.NewHTTPError(http.StatusInternalServerError, "invalid traq stamp uuid").Wrap(err)
			}

			fileUUID, err := parseOpenAPIUUID(stamp.FileId)
			if err != nil {
				return nil, echo.NewHTTPError(http.StatusInternalServerError, "invalid traq stamp file uuid").Wrap(err)
			}

			traqStamps = append(traqStamps, openapi.TraqStamp{
				FileId: fileUUID,
				Id:     stampUUID,
				Name:   stamp.Name,
			})
		}

		return traqStamps, nil
	})
}

// (GET /traq/channels)
func (h Handler) GetTraqChannels(ctx *echo.Context) error {
	return h.serveCachedTraqJSON(ctx, "channels", func(fetchCtx context.Context) (any, error) {
		channels, err := h.TraqClient.GetChannels(fetchCtx)
		if err != nil {
			return nil, echo.NewHTTPError(http.StatusInternalServerError, "failed to get traq channels").Wrap(err)
		}
		if channels == nil {
			return openapi.TraqChannels{}, nil
		}

		traqChannels, err := mapTraqChannels(channels.Public)
		if err != nil {
			return nil, echo.NewHTTPError(http.StatusInternalServerError, "failed to map traq channels").Wrap(err)
		}

		return traqChannels, nil
	})
}

func parseOpenAPIUUID(raw string) (openapi_types.UUID, error) {
	parsed, err := uuid.Parse(raw)
	if err != nil {
		return openapi_types.UUID{}, err
	}
	return openapi_types.UUID(parsed), nil
}

func mapTraqChannels(channels []traq.Channel) (openapi.TraqChannels, error) {
	pathByID := make(map[string]string, len(channels))
	channelByID := make(map[string]traq.Channel, len(channels))
	for _, channel := range channels {
		channelByID[channel.Id] = channel
	}

	var buildPath func(channel traq.Channel) string
	buildPath = func(channel traq.Channel) string {
		if cachedPath, ok := pathByID[channel.Id]; ok {
			return cachedPath
		}

		current := "/" + channel.Name
		parentID := channel.ParentId.Get()
		if parentID != nil {
			if parent, ok := channelByID[*parentID]; ok {
				current = strings.TrimRight(buildPath(parent), "/") + current
			}
		}

		pathByID[channel.Id] = current
		return current
	}

	traqChannels := make(openapi.TraqChannels, 0, len(channels))
	for _, channel := range channels {
		channelUUID, err := parseOpenAPIUUID(channel.Id)
		if err != nil {
			return nil, err
		}
		path := buildPath(channel)
		traqChannels = append(traqChannels, openapi.TraqChannel{
			Id:   channelUUID,
			Name: channel.Name,
			Path: &path,
		})
	}
	return traqChannels, nil
}
