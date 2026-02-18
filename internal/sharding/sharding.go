package sharding

import (
	"hash/crc32"
)

// GetShardIndex calculates which shard a userID belongs to.
func GetShardIndex(userID string, shardCount int) int {
	if shardCount <= 0 {
		return 0
	}
	checksum := crc32.ChecksumIEEE([]byte(userID))
	index := int(checksum) % shardCount
	if index < 0 {
		index = -index
	}
	return index
}
