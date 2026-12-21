package handler

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInvalidSortRejectedBeforeQuery(t *testing.T) {
	t.Parallel()
	for _, path := range []string{
		"/api/questionnaires?sort=traqid",
		"/api/questionnaires/1/responses?sort=title",
		"/api/questionnaires/1/responses?sort=-1",
	} {
		t.Run(path, func(t *testing.T) {
			t.Parallel()
			// 一覧ごとに異なるキーを受け付ける。無効な条件ではリポジトリを呼ばない。
			e, _ := newHandlerServer(t, true)
			assert.Equal(t, http.StatusBadRequest, serve(e, http.MethodGet, path, "").Code)
		})
	}
}
