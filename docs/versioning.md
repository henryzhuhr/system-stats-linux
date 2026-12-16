# 分支与版本规范

## 分支与合并

main 是唯一长期开发主线。每项变更从最新 main 创建短期分支，采用小写英文和连字符，例如 feat/cpu-collector、fix/counter-reset、docs/api、chore/project-bootstrap。

通过 PR 合并到 main。说明影响、验证结果和兼容性，按 AGENTS.md 完成公开前检查。使用 squash 合并，保留共同作者署名，合并后删除短期分支。合并提交也遵循下方的中文提交格式。

需要维护旧版本时，从对应发布标签创建 release/X.Y，仅接收修复。紧急修复从受影响版本创建 hotfix/主题，经 PR 合入对应维护线并同步回 main。停止维护后删除维护分支，保留标签。

## 提交信息

标题以一个与变更类型对应的 Emoji 开头，随后写英文类型、半角冒号、空格和中文摘要。正文用中文分段说明改动原因、行为和验证结果。破坏性变更在类型后加 `!`，并在正文写明迁移步骤。

| 类型 | 用途 |
| --- | --- |
| ✨ feat | 新增功能 |
| 🐛 fix | 修复缺陷 |
| 📝 docs | 更新文档 |
| ♻️ refactor | 重构代码 |
| ⚡️ perf | 优化性能 |
| 🧪 test | 补充测试 |
| 📦 build | 调整构建或打包 |
| 👷 ci | 调整持续集成 |
| 🔧 chore | 维护工程配置 |

```text
🐛 fix: 修复网卡计数器回退时的速率计算

计数器回退时丢弃旧基线，当前采样的速率返回 null，下一次有效采样恢复计算。

使用合成数据验证了计数回退和后续采样恢复。

Co-authored-by: Codex <noreply@openai.com>
```

## 版本选择

遵循 [SemVer 2.0.0](https://semver.org/lang/zh-CN/)。公共契约包括 HTTP 路由、JSON 字段、指标单位和含义、配置项及容器启动方式。以本次影响最大的变化决定版本。

| 变化 | 1.0.0 起 | 0.x 阶段 |
| --- | --- | --- |
| 不兼容，例如移除字段 | 主版本加一 | 次版本加一，标注迁移步骤 |
| 兼容新增或弃用 | 次版本加一 | 次版本加一 |
| 兼容修复 | 修订号加一 | 修订号加一 |

升级高位时低位归零。纯文档修改无需单独发版。首个可运行版本计划为 v0.1.0，公共契约稳定后发布 v1.0.0。候选版按 v0.1.0-rc.1、v0.1.0-rc.2 递增。

## 交付流程

1. 在 chore/release-vX.Y.Z 分支将 CHANGELOG.md 的未发布变更整理到带日期的版本条目，列出升级步骤和已知限制。
2. 在 Linux 上通过 Go 测试、竞态检测、镜像构建、Compose 配置检查和健康接口冒烟测试。核对宿主机指标及发布内容的隐私检查结果。
3. PR 合并后在验证过的主线或维护线提交上创建附注标签 vX.Y.Z。Git 标签、GitHub Release 和 Docker 镜像使用相同版本标签，程序版本由构建时的 Git 标签提供。
4. 发布说明记录提交 SHA、镜像摘要和升级命令。候选版标为预发布。禁止覆盖已发布标签或镜像，修复需发新版本。
5. 部署固定版本。回滚时将 STATS_IMAGE 恢复为上一兼容版本，执行 docker compose pull 和 docker compose up -d，检查 /healthz。

## 发布准备与校验

仓库根目录的 `VERSION` 记录目标版本，不带 v 前缀。已发布版本以远端附注标签为准。准备发布时更新 VERSION、变更记录和前端版本。在 front 目录运行 `npm version "$(cat ../VERSION)" --no-git-tag-version --allow-same-version`，同步提交 package.json 与 package-lock.json。项目使用 SemVer 的正式版本和 rc 预发布版本，例如 `0.1.0-rc.1`。候选版通过验收后，用单独的发布准备分支将版本改为 `0.1.0`。

- 日常开发从最新 main 分出短期分支。首版例外，main 只有空提交，首个候选版从已集成基础功能的 feat/core 切出，经 PR 合入 main。
- 发布准备分支名为 `chore/release-v<版本>`，只做版本整理和发布验证。后续功能另开分支。旧版维护线仍使用 `release/X.Y`。
- `sh scripts/check.sh` 自动校验暂存快照中的版本和发布准备分支名。创建附注标签前，用 `sh scripts/check-version.sh refs/tags/v0.1.0-rc.1` 核对拟发布标签，版本号按实际替换。
- 仅推送明确指定的项目分支或标签。以 `local-only/` 开头的分支仅供本地留存，禁止推送。
