package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeLimitFile は内容 content の cgroup ファイルを一時ディレクトリに作ってパスを返す
func writeLimitFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "memory.max")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestCgroupMemoryLimit(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "missing")
	tests := []struct {
		name      string
		contents  []string
		withMiss  bool
		wantLimit int64
		wantOK    bool
	}{
		{name: "v2 の上限を読む", contents: []string{"536870912\n"}, wantLimit: 512 << 20, wantOK: true},
		{name: "読めないファイルは飛ばして v1 を読む", contents: []string{"1073741824\n"}, withMiss: true, wantLimit: 1 << 30, wantOK: true},
		{name: "v2 の max は無制限として次を見る", contents: []string{"max\n", "268435456"}, wantLimit: 256 << 20, wantOK: true},
		{name: "v1 の巨大な値は無制限", contents: []string{"9223372036854771712\n"}},
		{name: "0や負の値は無視する", contents: []string{"0", "-1"}},
		{name: "数値でない値は無視する", contents: []string{"abc"}},
		{name: "どのファイルもない", withMiss: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var paths []string
			if tc.withMiss {
				paths = append(paths, missing)
			}
			for _, content := range tc.contents {
				paths = append(paths, writeLimitFile(t, content))
			}
			limit, ok := cgroupMemoryLimit(paths)
			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.wantLimit, limit)
		})
	}
}

func TestConfigureMemoryLimit(t *testing.T) {
	t.Parallel()

	limitFile := writeLimitFile(t, "1000000000\n")
	tests := []struct {
		name    string
		env     map[string]string
		paths   []string
		wantSet int64
		wantOK  bool
	}{
		{name: "cgroup の上限の90%を設定する", paths: []string{limitFile}, wantSet: 900000000, wantOK: true},
		{name: "空の GOMEMLIMIT は未指定と同じ", env: map[string]string{"GOMEMLIMIT": " "}, paths: []string{limitFile}, wantSet: 900000000, wantOK: true},
		{name: "GOMEMLIMIT が指定されていれば触らない", env: map[string]string{"GOMEMLIMIT": "200MiB"}, paths: []string{limitFile}},
		{name: "cgroup の上限がなければ触らない", paths: []string{writeLimitFile(t, "max")}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var set []int64
			limit, ok := configureMemoryLimit(lookupFrom(tc.env), tc.paths, func(limit int64) int64 {
				set = append(set, limit)
				return 0
			})
			assert.Equal(t, tc.wantOK, ok)
			assert.Equal(t, tc.wantSet, limit)
			if tc.wantOK {
				assert.Equal(t, []int64{tc.wantSet}, set)
			} else {
				assert.Empty(t, set)
			}
		})
	}
}
