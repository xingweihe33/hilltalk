# hilltalk 服务器部署手册

本文覆盖 CAS 与爬虫之外的上线准备。生产编排使用 `compose.prod.yaml`：Caddy 自动申请 HTTPS 证书，Go API、MySQL、Redis 只运行在 Docker 内网，对公网仅开放 80/443。

## 1. 服务器与域名

建议使用受支持的 Ubuntu LTS，安装 Docker Engine 与 Compose Plugin。将域名 A/AAAA 记录指向服务器，并在云安全组和主机防火墙中仅开放：

- `22/tcp`：SSH，最好限制管理 IP 并禁用密码登录；
- `80/tcp`：证书签发及 HTTP 跳转；
- `443/tcp`：网站 HTTPS。

不要开放 MySQL 3306、Redis 6379 或对象存储管理端口。服务器时间同步必须正常。

## 2. 对象存储

在云 OSS/S3 中预先创建私有管理、公开读图片的 Bucket，并配置独立的最小权限账号，仅允许该 Bucket 的 `PutObject`/`GetObject`。建议使用独立媒体域名和 CDN，开启版本控制、生命周期与防盗链策略。

生产后端不会自动创建 Bucket 或修改 Bucket Policy。将内部 API Endpoint 与公开媒体 Endpoint 分别填入 `.env.production`。

## 3. 生产配置与密钥

```bash
cp .env.production.example .env.production
vi .env.production
chmod +x scripts/*.sh
./scripts/init-prod-secrets.sh
```

`.env.production` 至少填写真实域名、当前学期及 S3 配置。`secrets/` 不进入 Git；脚本随机生成 MySQL/Redis 密码，并交互读取 S3 密钥。正式环境不得继续使用本地密码 `00000000`。

## 4. 首次部署

```bash
./scripts/deploy-prod.sh
docker compose --env-file .env.production -f compose.prod.yaml ps
curl -fsS https://你的域名/healthz
```

部署顺序固定为 MySQL 健康检查 → 一次性迁移任务 → Redis → Go API → Caddy。迁移失败时后端不会启动。首次上线后立即使用测试账号登录并修改初始密码；修改密码会撤销所有已有会话。

## 5. 上线验收

- HTTPS 证书有效，HTTP 自动跳转 HTTPS，Cookie 含 `Secure`、`HttpOnly`、`SameSite=Lax`；
- 未登录访问受保护接口返回 401，缺少 CSRF Header 的写请求返回 403；
- 登录、帖子、评论、点赞、评价待审、提名、举报、后台审核、图片上传均完成一次真实验证；
- MySQL/Redis 无公网端口，Caddy/API 日志无密码、Session 或个人敏感信息；
- 演示内容显示“演示数据”，真实账号行为正常落库；
- 配置外部可用性探测、磁盘/CPU/内存告警、容器重启告警、MySQL 慢查询与容量告警。

## 6. 备份与恢复

MySQL 是核心事实数据，至少每日全量备份并加密上传到异地存储；Redis 仅保存缓存与 Session，不作为核心数据恢复来源；图片按 OSS 提供商的版本控制和跨区域复制策略保护。

```bash
./scripts/backup-prod.sh
```

应设置保留周期（如 7 日每日、4 周每周、12 月每月），并至少每季度在隔离环境执行恢复演练。不要在未验证备份前清理旧备份。

## 7. 更新与回滚

更新前先备份并检查迁移。执行 `./scripts/deploy-prod.sh` 后完成健康检查和核心冒烟测试。数据库迁移采用只向前策略；应用回滚前必须确认旧版本兼容已迁移的表结构。镜像和源码版本应使用 Git Tag 固定，不要依赖 `latest`。

## 8. 尚需外部完成的事项

- 将代码放入私有 Git 仓库并配置 CI：Go 测试、前端构建、镜像漏洞扫描和受控发布；
- 购买/配置生产 OSS、域名 DNS、云防火墙、异地备份和监控告警服务；
- 制定隐私政策、用户协议、举报处置规范、数据保留与账号注销流程；
- 公测前补充第三方内容安全服务；现有敏感词与人工审核适合小规模试运行，不应视为完整合规方案；
- CAS 与爬虫按约定暂不在本批次启用。
