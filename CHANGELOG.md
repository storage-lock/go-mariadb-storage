# Changelog

## v0.2.0
_发布日期：2027-01-01_

- feat: 新增显式 `Health` 转发到内嵌 `MysqlStorage`；依赖升级到 go-sql-based-storage v0.1.6 / go-mysql-storage v0.1.3。
- test: `health_test.go` 连真实 MariaDB 覆盖健康 / 连接管理器 Shutdown 后 / 零值三条路径（`Close()` 对 SQL 基类是 no-op，必须关连接池才能模拟「库被摘掉」）。

## v0.1.3
_发布日期：2026-12-30_

- build: 依赖对齐到 go-storage v0.2.0 / go-storage-lock v0.3.8

## v0.0.3
_发布日期：2026-10-24_

- build: use published go-events v0.0.5
- test: 新增真实 MariaDB 语义套件测试（storage-test-helper 接口级）

## v0.0.2
_发布日期：2026-10-12_

- build: 依赖改为已发布版本，移除本地 replace

## v0.0.1
_发布日期：2026-10-12_

- fix: 补回丢失的 Capabilities 实现

## v0.1.2
_发布日期：2026-12-30_

### 测试

- 临时探针 zz_* 转正为正式回归测试

