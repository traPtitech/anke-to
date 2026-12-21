package main

import (
	"os"
	"strconv"
	"strings"
)

// cgroupMemoryLimitFiles コンテナのメモリ上限を読むファイル (cgroup v2, v1 の順)
var cgroupMemoryLimitFiles = []string{
	"/sys/fs/cgroup/memory.max",
	"/sys/fs/cgroup/memory/memory.limit_in_bytes",
}

// memoryLimitRatio cgroup の上限に対するソフトメモリ上限の割合。
// 残りはスタックや GC 対象外のメモリ、計測誤差のための余白にする
const memoryLimitRatio = 0.9

// unlimitedMemoryThreshold これ以上の上限は無制限とみなす。
// cgroup v1 は無制限のとき 9223372036854771712 のような巨大な値を返す
const unlimitedMemoryThreshold int64 = 1 << 60

// cgroupMemoryLimit 最初に読めた有効な cgroup のメモリ上限 (バイト) を返す。上限がなければ false を返す
func cgroupMemoryLimit(paths []string) (int64, bool) {
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		// cgroup v2 は無制限のとき "max" を返すので、数値として読めない値は無視する
		limit, err := strconv.ParseInt(strings.TrimSpace(string(raw)), 10, 64)
		if err != nil || limit <= 0 || limit >= unlimitedMemoryThreshold {
			continue
		}
		return limit, true
	}
	return 0, false
}

// configureMemoryLimit GOMEMLIMIT が指定されていなければ、cgroup のメモリ上限の90%を
// Go ランタイムのソフトメモリ上限にする。上限に近づくと GC が積極的に走り、OOM Kill されにくくなる。
// 設定した値と、設定したかどうかを返す
func configureMemoryLimit(lookupEnv func(string) (string, bool), paths []string, setMemoryLimit func(int64) int64) (int64, bool) {
	// GOMEMLIMIT はランタイムが起動時に読むので、明示されていればそちらを優先する
	if value, ok := lookupEnv("GOMEMLIMIT"); ok && strings.TrimSpace(value) != "" {
		return 0, false
	}
	limit, ok := cgroupMemoryLimit(paths)
	if !ok {
		return 0, false
	}
	soft := int64(float64(limit) * memoryLimitRatio)
	setMemoryLimit(soft)
	return soft, true
}
