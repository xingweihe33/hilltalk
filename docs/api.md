# hilltalk API 约定

基础路径：`/api/v1`。机器可读契约见 [openapi.yaml](./openapi.yaml)。

成功响应保持前端现有字段，直接返回对象或数组，不额外包裹 `data`；错误统一为：

```json
{ "code": "VALIDATION_ERROR", "message": "请求不符合要求", "details": null }
```

## 认证与安全

- `POST /auth/login` 成功后写入 HttpOnly 会话 Cookie 和可读的 `hilltalk_csrf` Cookie，响应体不暴露 Session Token。
- 浏览器自动携带 Cookie；所有 `POST`、`PATCH` 等写请求还需发送 `X-CSRF-Token`，值与 `hilltalk_csrf` Cookie 一致。
- 服务端脚本仍可使用 `Authorization: Bearer <opaque-token>`，Bearer 请求不需要 CSRF Header。
- 正式环境关闭自主注册、启用 Secure Cookie，并默认要求登录后读取内容。
- 修改密码会注销该用户全部会话；管理员禁言或封禁用户时同样撤销全部会话。

## 前端兼容结构

- 帖子：`id`、`official`、`demo`、`channel`、`title`、`excerpt`、`author`、`time`、`tags`、`likes`、`comments`、`liked`，以及可选 `image`。
- 评价对象：`id`、`name`、`sub`、`score`、`count`、`badges`、`metrics`、`demo`。
- 资讯：`id`、`type`、`title`、`source`、`date`、`hot`、`summary`、`demo`。
- 排行项：`[nickname, college, effectiveReviewCount, qualityIndex]`。
- 当前用户：`{ profile, privacy, stats, notifications, role }`。
- `POST /content` 保留为现有发布弹窗的兼容入口。

## 审核与上传

- 新评价默认进入 `pending`，审核通过后才计入对象评分、用户统计及排行榜。
- 举报、评价、提名及管理员审计接口位于 `/reports` 和 `/admin/*`；管理员操作写入不可变审计记录。
- 正式环境使用 `POST /uploads/image`。后端校验真实 MIME、文件大小和像素数，重新编码 JPEG/PNG 以去除元数据，再写入对象存储。
- `/uploads/presign` 仅供本地兼容测试，正式配置中关闭。
- 冷启动种子内容带 `demo: true`，正式用户数据不带该标记；排行榜排除演示用户。

CAS 与校园资讯爬虫仍未启用，待完成校方授权及身份系统对接后单独实施。
