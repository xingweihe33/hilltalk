# 小山有话说（hilltalk）

山东大学校园论坛、课程/菜品评价、校园资讯与荣誉榜聚合平台。

## 本地部署

需要 Docker Desktop。项目已配置 MySQL、Redis、RustFS 对象存储和 Go/Gin API：

```powershell
docker compose up -d --build
docker compose ps
powershell -ExecutionPolicy Bypass -File .\scripts\smoke-local.ps1
```

启动前端开发服务：

```powershell
cd frontend
npm install
npm run dev
```

浏览器访问 `http://127.0.0.1:5173`。CAS 接入前的本地试运行账号为 `202300450154`，密码同为 `202300450154`；该账号的帖子、评论、点赞、评价和个人资料均作为正式数据写入 MySQL/Redis，不会在退出登录后清除。

API 地址为 `http://127.0.0.1:8080/api/v1`，完整接口契约见 [`docs/openapi.yaml`](docs/openapi.yaml)，后端运维说明见 [`backend/README.md`](backend/README.md)，服务器部署前检查项见 [`docs/deployment.md`](docs/deployment.md)。

本地 MySQL、Redis 和对象存储密码统一为 `00000000`，仅绑定回环地址，禁止将这些凭据用于服务器部署。
