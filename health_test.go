package mariadb_storage

import (
	"context"
	"os"
	"testing"

	"github.com/storage-lock/go-storage"
	"github.com/stretchr/testify/assert"
)

// TestMariadbStorageHealth 验证 storage.HealthCheckable 的真实行为：
// 连得上时返回 nil，关掉底层连接池之后必须报错（而不是把挂掉的库报成健康），
// 零值（未初始化）不得 panic。
func TestMariadbStorageHealth(t *testing.T) {
	dsn := os.Getenv("STORAGE_LOCK_MARIADB_DSN")
	if dsn == "" {
		dsn = "root:rootpass@tcp(127.0.0.1:13310)/storage_lock_test"
	}
	ctx := context.Background()
	cm := NewMariadbConnectionManagerFromDsn(dsn)
	s, err := NewMariadbStorage(ctx, NewMariadbStorageOptions().SetConnectionManager(cm))
	if err != nil {
		t.Skipf("MariaDB 不可用，跳过：%v", err)
	}
	var health storage.HealthCheckable = s
	assert.Nil(t, health.Health(ctx))

	// 连接池被 Shutdown（等价于进程准备退出/数据库被摘掉）之后，
	// /health 必须翻成不健康——否则编排层永远不会重启这个实例。
	assert.Nil(t, cm.Shutdown(ctx))
	assert.NotNil(t, health.Health(ctx))

	// 零值不得 panic。
	var zero MariadbStorage
	assert.NotNil(t, zero.Health(ctx))
}
