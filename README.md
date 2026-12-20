# Sub2API 账号智测镜像

基于 [Wei-Shaw/sub2api](https://github.com/Wei-Shaw/sub2api) 的最新正式 Release，仅维护管理接口补丁。沿用官方前端、运行镜像、数据库迁移和配置。许可证见 LICENSE。每次发布附带修改后的完整源码、镜像归档和校验文件。

## 使用

镜像为 `ghcr.io/dixtdf/sub2api-test:v0.2.30`，支持 linux/amd64 和 linux/arm64。可用相同版本的无 v 标签或 latest。生产环境建议固定版本和 digest。也可以从 GitHub Releases 下载对应架构归档，核对 SHA256SUMS 后用 docker load 导入。

沿用官方部署配置，仅替换同版本的应用镜像。保留 PostgreSQL、Redis、配置、JWT 和加密密钥。跨版本更新前先备份，并检查官方迁移说明。自动发布不会自动升级生产数据库。

## 逐账号测试

在原有管理鉴权下向 `POST /api/v1/admin/accounts/{id}/test` 提交 JSON。OpenAI Responses 文本路径支持 prompt 和 reasoning_effort，省略提示词继续使用 hi。设置 diagnostics 为 true 时跳过测试成功后的自动恢复。普通测试保留官方恢复逻辑。示例请求体如下。

```json
{"model_id":"gpt-5.4","prompt":"输出一段可运行的 SVG 动画 HTML","reasoning_effort":"high","diagnostics":true}
```

## 构建和跟版

仅使用 GitHub Actions。每小时检查官方最新非预发布版本，main 推送或手动运行可重建。按上游 commit 应用补丁，执行模拟账号测试，使用官方 Dockerfile.goreleaser 打包两个架构。补丁冲突或测试失败会停止发布。正式镜像保留官方版本号，OCI 标签记录两边提交。长期无提交的公共仓库请留意 GitHub 定时任务停用通知。
