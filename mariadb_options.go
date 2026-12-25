package mariadb_storage

import (
	"database/sql"
	mysql_storage "github.com/storage-lock/go-mysql-storage"
	"github.com/storage-lock/go-storage"
)

// MariadbStorageOptions 创建基于Maria为Storage的选项
type MariadbStorageOptions struct {
	*mysql_storage.MysqlStorageOptions
}

func NewMariadbStorageOptions() *MariadbStorageOptions {
	return &MariadbStorageOptions{
		MysqlStorageOptions: mysql_storage.NewMysqlStorageOptions(),
	}
}

func (x *MariadbStorageOptions) SetConnectionManager(connManager storage.ConnectionManager[*sql.DB]) *MariadbStorageOptions {
	x.ConnectionManager = connManager
	return x
}

// SetTimeProvider 注入外部时间源。MariadbStorageOptions 内嵌 MysqlStorageOptions，
// 时间源最终由 MySQL 基类实现使用；传 nil 表示用服务端时间。
func (x *MariadbStorageOptions) SetTimeProvider(timeProvider storage.TimeProvider) *MariadbStorageOptions {
	x.MysqlStorageOptions.SetTimeProvider(timeProvider)
	return x
}

