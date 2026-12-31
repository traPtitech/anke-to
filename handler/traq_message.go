package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/traPtitech/anke-to/openapi"
	traqAPI "github.com/traPtitech/anke-to/traq"
	traq "github.com/traPtitech/go-traq"
)

// Bot のトークンで取得するため、Bot だけが見られる DM などを利用者に見せないように、
// 全メンバーが見られる公開チャンネルのものだけを返す。それ以外は存在しないものとして扱う。

// (GET /traq/messages/{messageID})
func (h Handler) GetTraqMessage(ctx *echo.Context, messageID openapi.TraqMessageIDInPath) error {
	return h.serveCachedTraqJSON(ctx, "messages/"+messageID.String(), func(fetchCtx context.Context) (any, error) {
		message, err := h.TraqClient.GetMessage(fetchCtx, messageID.String())
		if err != nil {
			return nil, traqLookupError("message", err)
		}
		channelPath, err := h.publicChannelPath(fetchCtx, message.ChannelId)
		if err != nil {
			return nil, traqLookupError("message channel", err)
		}
		author, err := h.TraqClient.GetUser(fetchCtx, message.UserId)
		if err != nil {
			return nil, traqLookupError("message author", err)
		}
		authorID, err := parseOpenAPIUUID(author.Id)
		if err != nil {
			return nil, traqLookupError("message author id", err)
		}
		iconFileID, err := parseOpenAPIUUID(author.IconFileId)
		if err != nil {
			return nil, traqLookupError("message author icon", err)
		}

		return openapi.TraqMessage{
			Id:      messageID,
			Content: message.Content,
			Author: openapi.TraqUser{
				Id:          authorID,
				Name:        author.Name,
				DisplayName: &author.DisplayName,
				IconFileId:  iconFileID,
				IsBot:       author.Bot,
			},
			ChannelPath: channelPath,
			CreatedAt:   message.CreatedAt,
			UpdatedAt:   message.UpdatedAt,
		}, nil
	})
}

// (GET /traq/files/{fileID})
func (h Handler) GetTraqFile(ctx *echo.Context, fileID openapi.TraqFileIDInPath) error {
	return h.serveCachedTraqJSON(ctx, "files/"+fileID.String(), func(fetchCtx context.Context) (any, error) {
		meta, err := h.publicFileMeta(fetchCtx, fileID.String())
		if err != nil {
			return nil, traqLookupError("file", err)
		}
		file := openapi.TraqFile{Id: fileID, Name: meta.Name, Mime: meta.Mime}
		for _, thumbnail := range meta.Thumbnails {
			if thumbnail.Type == traq.THUMBNAILTYPE_IMAGE && thumbnail.GetWidth() > 0 && thumbnail.GetHeight() > 0 {
				file.Thumbnail = &openapi.TraqFileThumbnail{
					Width:  int(thumbnail.GetWidth()),
					Height: int(thumbnail.GetHeight()),
				}
			}
		}
		return file, nil
	})
}

// anke-to のオリジンで開いてもスクリプトが動かない形式に限る
var thumbnailContentTypes = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

// (GET /traq/files/{fileID}/thumbnail)
func (h Handler) GetTraqFileThumbnail(ctx *echo.Context, fileID openapi.TraqFileIDInPath) error {
	reqCtx := ctx.Request().Context()
	if _, err := h.publicFileMeta(reqCtx, fileID.String()); err != nil {
		return traqLookupError("file", err)
	}
	res, err := h.TraqClient.OpenFileThumbnail(reqCtx, fileID.String())
	if err != nil {
		return traqLookupError("thumbnail", err)
	}
	defer res.Body.Close()
	contentType := res.Header.Get("Content-Type")
	if !slices.Contains(thumbnailContentTypes, contentType) {
		return traqLookupError("thumbnail", fmt.Errorf("unexpected content type %q", contentType))
	}

	header := ctx.Response().Header()
	header.Set("Cache-Control", "private, max-age=86400")
	header.Set("X-Content-Type-Options", "nosniff")
	return ctx.Stream(http.StatusOK, contentType, res.Body)
}

func (h Handler) publicFileMeta(ctx context.Context, fileID string) (*traq.FileInfo, error) {
	meta, err := h.TraqClient.GetFileMeta(ctx, fileID)
	if err != nil {
		return nil, err
	}
	// アイコンやスタンプの画像は、どのチャンネルにも属さない
	if _, err := h.publicChannelPath(ctx, meta.GetChannelId()); err != nil {
		return nil, err
	}
	return meta, nil
}

// publicChannels は公開チャンネルの ID からパスを引く表を保持する。
// 一覧は数千件あり、画像1枚ごとに解析し直すと CPU の少ない環境で数秒かかる。
type publicChannels struct {
	mu        sync.Mutex
	pathByID  map[string]string
	expiresAt time.Time
}

// publicChannelPath は公開チャンネルのパスを返す。公開チャンネルでなければ traqAPI.ErrNotFound を返す。
func (h Handler) publicChannelPath(ctx context.Context, channelID string) (string, error) {
	cache := h.publicChannels
	// 取得中もロックを持ち、同時に来たリクエストが同じ一覧を重ねて解析しないようにする
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if !time.Now().Before(cache.expiresAt) {
		// 後続も結果を待っているので、最初の利用者が離れても取得を続ける
		list, err := h.TraqClient.GetChannels(context.WithoutCancel(ctx))
		if err != nil {
			return "", err
		}
		if list == nil {
			return "", traqAPI.ErrNotFound
		}
		channels, err := mapTraqChannels(list.Public)
		if err != nil {
			return "", err
		}
		cache.pathByID = make(map[string]string, len(channels))
		for _, channel := range channels {
			cache.pathByID[channel.Id.String()] = *channel.Path
		}
		cache.expiresAt = time.Now().Add(h.TraqClient.CacheTTL())
	}
	if path, ok := cache.pathByID[channelID]; ok {
		return path, nil
	}
	return "", traqAPI.ErrNotFound
}

func traqLookupError(what string, err error) error {
	if errors.Is(err, traqAPI.ErrNotFound) {
		return echo.NewHTTPError(http.StatusNotFound, "traq "+what+" not found").Wrap(err)
	}
	return echo.NewHTTPError(http.StatusInternalServerError, "failed to get traq "+what).Wrap(err)
}
