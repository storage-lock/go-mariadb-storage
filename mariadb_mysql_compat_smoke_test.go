package mariadb_storage

import (
	"context"
	"os"
	"testing"

	"github.com/storage-lock/go-storage"
	storage_lock "github.com/storage-lock/go-storage-lock"
	"github.com/stretchr/testify/assert"
)

// 需要真实 MariaDB；没有时跳过而不是失败。
//
// 此前这里写死本地 DSN 并断言 err 为 nil，CI 上没有数据库于是断言失败、
// 随后继续用 nil 的 s 调 Capabilities()，直接 panic，把整个包拖红。
// 集成测试的正确行为是"环境不具备就 skip"，不是让所有 CI 变红。
func TestMariadbStorageMysqlCompatSmoke(t *testing.T) {
	dsn := os.Getenv("STORAGE_LOCK_MARIADB_DSN")
	if dsn == "" {
		dsn = "root:rootpass@tcp(127.0.0.1:13307)/storage_lock_test"
	}
	ctx := context.Background()
	cm := NewMariadbConnectionManagerFromDsn(dsn)
	s, err := NewMariadbStorage(ctx, NewMariadbStorageOptions().SetConnectionManager(cm))
	if err != nil {
		t.Skipf("MariaDB 不可用，跳过集成测试: %v", err)
	}
	caps := s.Capabilities()
	assert.Contains(t, caps, storage.CapabilityCAS)
	info := &storage.LockInformation{LockId: "smoke-lock", OwnerId: "owner-1", Version: 1}
	_ = s.DeleteWithVersion(ctx, "smoke-lock", 999, info)
	assert.Nil(t, s.CreateWithVersion(ctx, "smoke-lock", 1, info))
	lock, err := storage_lock.NewStorageLock(s, "smoke-lock-2")
	assert.Nil(t, err)
	assert.Nil(t, lock.Lock(ctx, "smoke-owner"))
	assert.Nil(t, lock.UnLock(ctx, "smoke-owner"))
	_ = s.DeleteWithVersion(ctx, "smoke-lock", 1, info)
}
