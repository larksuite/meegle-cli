# Meegle CLI

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Node.js](https://img.shields.io/badge/node-%3E%3D16-brightgreen.svg)](https://nodejs.org/)
[![npm version](https://img.shields.io/npm/v/@lark-project/meegle.svg)](https://www.npmjs.com/package/@lark-project/meegle)

[English](./README.md) | [简体中文](./README.zh-CN.md)

飞书项目（[Meegle](https://meegle.com?utm_source=github&utm_medium=readme&utm_campaign=meegle_cli) / [Lark Project](https://project.feishu.cn?utm_source=github&utm_medium=readme&utm_campaign=meegle_cli)）命令行工具。在终端中管理工作项、查看排期、搜索数据，无需打开浏览器。

[安装](#安装) · [快速开始](#快速开始人类用户) · [Agent Skill](#ai-agent-skill) · [命令](#命令一览) · [企业扩展](#企业-cli-扩展) · [认证](#认证) · [配置](#配置) · [诊断](#失败命令诊断) · [安全](#安全与风险提示) · [贡献](#贡献)

## 为什么选择 Meegle CLI？

- **Agent 友好** — 安装向导会安装内置 AI Agent Skill，把 Meegle 操作手册喂给 Trae、Claude Code、Cursor、Windsurf、Gemini CLI 等主流 Agent。CLI 命令同时面向人类和 Agent 设计，结构化 JSON 输出、`--dry-run` 预览、`--device-code` 无 TTY 流程
- **覆盖完整** — 16 个业务域（工作项、工作流、子任务、评论、工时、关联、我的工作、视图、图表、团队、用户、空间、附件、交付物、资源库、WBS 计划表），50+ 命令映射到 Meegle 核心能力
- **两层参数模型** — 日常用 `--flag-name` 轻便直接，复杂载荷（如 `fields[]`）用 `--params <json>` 兜底 —— 按场景选择合适粒度
- **输出格式灵活** — 支持 `json` / `table` / `ndjson` / `raw`，配合 `--select` 点路径投影可直接 pipe 给其他工具
- **默认安全** — 凭证存进系统 keychain、`${VAR}` 环境变量模板让 secret 不落地到 config 文件、多 profile 分离 staging / prod
- **支持企业扩展** — 企业通过编译期引用公开的 `cmd`、Credential、Transport、Platform 包构建自己的发行版，无需 Fork 本仓库

## 功能概览

| 域                                                 | 能力                                                                                     |
| -------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| 📋 [工作项](#workitem--工作项域)                   | 创建、查看、更新、批量读、MQL 查询、查看操作记录、读元数据                               |
| 🔀 [工作流](#workflow--工作流域)                   | 节点和状态流转、更新节点字段、列出可用流转和必填字段                                     |
| ✅ [子任务](#subtask--子任务)                      | 创建、更新、完成、回滚子任务                                                             |
| 💬 [评论](#comment--评论域)                        | 在工作项上添加和列出评论                                                                 |
| ⏱️ [工时](#workhour--工时域)                       | 列出工时记录、查看团队成员排期                                                           |
| 🔗 [关联](#relation--关系域)                       | 列出关联工作项、查看关联类型定义                                                         |
| 📌 [我的工作](#mywork--工作台域)                   | 查看本周 / 已完成 / 逾期待办                                                             |
| 👁️ [视图](#view--视图域)                           | 创建和更新固定视图、按名称搜索视图                                                       |
| 📊 [图表](#chart--度量域)                          | 列出视图下的图表、查看图表详情                                                           |
| 👥 [团队与用户](#team--user--人员域)               | 列出团队、团队成员、搜索用户、查看当前登录身份                                           |
| 🗂️ [空间](#project--空间域)                        | 按关键词搜索空间                                                                         |
| 📎 [附件](#attachment--附件域)                     | 两段式上传/下载协议 —— `prepare-*` 基础命令 + `+upload` / `+download` 端到端快捷命令     |
| 📦 [交付物](#deliverable--交付物域)                | 列出交付物及所属根工作项、来源工作项                                                     |
| 🧩 [资源库](#resource--资源库)                     | 创建资源模板、查看资源库配置                                                             |
| 🗓️ [WBS 计划表](#wbs--wbs-计划表)                  | 查询草稿 / 已发布计划行、创建 / 编辑 / 发布 / 重置草稿、查询草稿进度、列流程资源库元素   |
| 🔐 [认证与配置](#认证)                             | OAuth 登录、Device Code 流程、多 profile 配置、环境变量注入                              |
| 🔗 [URL 解析](#url--url-解析)                      | 离线解析飞书项目 / Meegle URL，输出 `url_kind` + 结构化字段                              |
| 🤖 [Agent Skill](#ai-agent-skill)                  | 内置 skill 供 Trae / Claude Code / Cursor / Windsurf / Gemini / Copilot 使用             |

## 安装

### 前置条件

- Node.js >= 16（自带 `npm` / `npx`）

运行安装向导：

```bash
npx @lark-project/meegle@latest install
```

向导会全局安装或升级 CLI、安装 AI Agent Skill、配置 Meegle host，并启动登录。

### 自动更新提示

通过 npm 分发的 CLI 在交互式终端启动时，最多每 24 小时检查一次 npm 最新版本。发现新版本后，会从 [CHANGELOG](https://github.com/larksuite/meegle-cli/blob/main/CHANGELOG.md#changed) 提取当前版本到最新版本之间已经发布的 `Added` 和 `Changed` 条目，并展示交互式功能上新提示：

```text
✨ Meegle CLI 有新版本: v<当前版本> → v<最新版本>

功能上新:
  v<版本号>
    • 新增: <功能摘要>

❯ 立即更新（推荐）
  稍后提醒
  使用 ↑/↓ 选择，按 Enter 确认
```

直接按 Enter 会先执行 `npm install -g @lark-project/meegle@latest` 更新 CLI，再通过 `meegle install` 使用的同一套安装方式 best-effort 更新 Meegle Agent Skill，最后继续原命令。当前环境缺少合适的 Skill 安装器、安装器不兼容或 Skill 下载失败时，只会提示已跳过，不会把成功的 CLI 更新改判为失败。选择**稍后提醒**后，24 小时内不再检查。这个轻量更新流程不会重新配置 host 或触发登录；需要完整的一站式设置时仍可运行 `meegle install`。

非交互/CI 环境、stdout 被管道接走、执行 `install` 或 Shell 补全命令时会跳过检查，保证结构化命令输出不变。也可以设置 `MEEGLE_NO_UPDATE_CHECK=1` 显式关闭。

## 快速开始（人类用户）

> **给 AI Agent 的提示：** 如果你是在替用户完成这套安装的 AI Agent，请直接跳到 [快速开始（AI Agent）](#快速开始ai-agent--ci--无头环境) —— 那里有你需要的非交互命令。

```bash
# 1. 安装 CLI + Skill，配置 host，并登录
npx @lark-project/meegle@latest install

# 2. 查看本周待办
meegle mywork todo --action this_week --page-num 1

# 3. 查看帮助
meegle --help
meegle workitem --help

# 4. 查看命令参数详情
meegle inspect workitem.create
```

## 快速开始（AI Agent / CI / 无头环境）

默认浏览器 OAuth 流程依赖真实 TTY。在 CI Runner、管道、Claude Code 这类环境里，使用同一个安装向导，但显式传入 host 并启用 Device Code 登录：

```bash
npx -y @lark-project/meegle@latest install --host <host> --device-code --lang zh
```

`<host>` 示例：`project.feishu.cn`、`meegle.com`，或自建租户域名（如 `your-tenant.example.com`）。

Device Code 流程会输出授权 URL；把链接发给用户，并保持命令运行直到用户在浏览器完成授权。

验证：

```bash
meegle auth status
```

完全无人值守的 CI（没有真人参与）请改用环境变量注入 token，参见 [沙盒 / CI](#沙盒--ci直接注入环境变量)。

## AI Agent Skill

安装向导会安装 `skills/meegle/`，这是一份可直接加载到 Trae、Claude Code、Cursor、Windsurf、Gemini CLI、GitHub Copilot CLI 等 Agent 的 skill。它会教 Agent 通过本 CLI 操作 Meegle，而不是从自然语言说明里猜命令形状。

### 覆盖内容

- **命令参考** — 每个 `meegle` resource / method 的必填参数与示例
- **MQL 搜索** — `workitem query` 的语法、运算符、作用域关键字
- **字段值** — 复杂字段载荷（数组、嵌套 JSON、日期区间）的写法
- **富文本** — Meegle 富文本编辑器支持的 Markdown 子集
- **SOP** — 创建工作项、节点流转、状态流转、更新字段等场景的分步剧本
- **授权守护** — 所有业务命令前强制先过 `meegle auth status`

### 使用方式

安装向导执行完成后，直接用自然语言和 Agent 对话。例如：

```
帮我看一下 PROJ 空间本周待办里的 P0 需求
```

Agent 会参考 skill，自动选择合适的 `meegle` 命令执行。配合 `--dry-run`（见 [安全](#安全与风险提示)）可以在 Agent 真正执行副作用前先预览请求。

## 命令一览

### workitem — 工作项域

| 命令 | 说明 |
|------|------|
| `workitem create` | 创建工作项 |
| `workitem get` | 查看工作项概况 |
| `workitem +batch-get` | 按 ID 批量读取工作项（客户端侧在 `workitem get` 之上做扇出；`+` 前缀代表场景/语法糖命令） |
| `workitem update` | 修改工作项字段 |
| `workitem query` | 使用 MQL 搜索工作项 |
| `workitem list-op-records` | 查看操作记录 |
| `workitem meta-types` | 查看工作项类型列表 |
| `workitem meta-create-fields` | 查看创建时可用字段 |
| `workitem meta-fields` | 查看字段配置 |
| `workitem meta-roles` | 查看角色配置 |

### workflow — 工作流域

| 命令 | 说明 |
|------|------|
| `workflow transition` | 流转或回滚节点 |
| `workflow transition-state` | 流转状态流状态 |
| `workflow get-node` | 查看节点详情 |
| `workflow update-node` | 修改节点 |
| `workflow meta-node-fields` | 查看节点字段配置 |
| `workflow list-state-transitions` | 查看可流转状态 |
| `workflow list-state-required` | 查看流转必填信息 |

### subtask — 子任务

| 命令 | 说明 |
|------|------|
| `subtask update` | 创建/修改/完成/回滚子任务 |

### comment — 评论域

| 命令 | 说明 |
|------|------|
| `comment add` | 添加评论 |
| `comment list` | 查看评论列表 |

### workhour — 工时域

| 命令 | 说明 |
|------|------|
| `workhour list-records` | 查看工时登记记录 |
| `workhour list-schedule` | 查看人员排期 |

### relation — 关系域

| 命令 | 说明 |
|------|------|
| `relation list` | 查看关联的工作项 |
| `relation meta-definitions` | 查看关联关系定义 |

### mywork — 工作台域

| 命令 | 说明 |
|------|------|
| `mywork todo` | 查看我的待办/已办 |

### view — 视图域

| 命令 | 说明 |
|------|------|
| `view create-fixed` | 创建固定视图 |
| `view get` | 查看视图详情 |
| `view update-fixed` | 更新固定视图 |
| `view search` | 按名称搜索视图 |
| `view list-multi-project-workitems` | 查看全景视图（multiProjectView）下的工作项列表 |

### chart — 度量域

| 命令 | 说明 |
|------|------|
| `chart get` | 查看图表详情 |
| `chart list` | 查看视图下的图表列表 |

### team / user — 人员域

| 命令 | 说明 |
|------|------|
| `team list` | 查看空间下的团队列表 |
| `team list-members` | 查看团队成员 |
| `user me` | 查看当前登录用户信息 |
| `user search` | 搜索用户信息 |

### project — 空间域

| 命令 | 说明 |
|------|------|
| `project search` | 搜索空间信息 |

### attachment — 附件域

| 命令 | 说明 |
|------|------|
| `attachment prepare-upload` | 上传预处理 —— 返回带签名的对象存储 URL 与分片计划 |
| `attachment prepare-download` | 下载预处理 —— 返回带签名的对象存储 URL 与分片计划 |
| `attachment +upload` | 端到端上传：预处理 + 签名 HTTP POST，返回 `file_token` 与文件元信息 |
| `attachment +download` | 端到端下载：预处理 + 签名 HTTP GET + 原子写文件，用于消费 `workitem get` / `comment list` 返回的 `file_url` |

### deliverable — 交付物域

| 命令 | 说明 |
|------|------|
| `deliverable list` | 列出交付物及其根工作项、来源工作项 |

### resource — 资源库

| 命令 | 说明 |
|------|------|
| `resource create` | 在启用资源库的工作项类型下创建资源模板（资源实例） |
| `resource meta-fields` | 查看资源库配置（资源字段、资源角色） |

### wbs — WBS 计划表

| 命令 | 说明 |
|------|------|
| `wbs list-draft-rows` | 在计划表草稿中按条件筛选行并返回指定字段 |
| `wbs list-instance-rows` | 在已发布的线上计划表实例中按条件筛选行并返回指定字段 |
| `wbs create-draft` | 为指定工作项实例创建新的计划表草稿 |
| `wbs edit-draft` | 对计划表草稿单行执行一次原子操作（新增 / 删除 / 恢复 / 排序 / 改名 / 改负责人 / 改排期），操作类型通过 `--params` 指定 |
| `wbs publish-draft` | 将编辑完成的草稿发布到线上 |
| `wbs reset-draft` | 将草稿重置为线上实例状态，放弃所有未发布的修改 |
| `wbs get-draft-progress` | 查询计划表草稿操作（创建 / 编辑 / 发布）的执行进度 |
| `wbs list-element-templates` | 列出流程资源库中的资源节点与资源任务模板 |

### ai-handoff — AI 助手接力

这组命令由 CLI 本地注册，不属于 MCP tool。`availability` 是准备 `query` 或关联上下文前的可选预检；预期内的业务拒绝属于成功探测，返回稳定的 `reject_code` 和仅用于展示的 `reject_msg`。依赖或传输异常走 CLI 通用错误模型。

`availability` 读取通用 `GET /goapi/v5/meeglecli/config` 探测结果中的 Handoff 配置及其 `mode`（`off`、`ask`、`auto`）。CLI 按 profile 缓存成功返回的完整配置快照至多 1 小时，依赖或传输异常不缓存。`preference handoff auto|ask|off` 成功、`auth login`、以及 `create-link` 被服务端拒绝时会立即失效配置缓存。`create-link` 不读缓存：它始终在服务端二次校验并直接创建链接。

create-link HTTP 响应始终包含 `available`：正常情况返回 HTTP 200 和 `available=true + url`；CLI 随后只把该 URL 的 host（含配置的端口）替换为当前登录域名，保留 scheme、path、query 和 fragment，使链接始终落在当前选择的 Meegle 或飞书项目环境。业务预期内的不可用返回 HTTP 200 和 `available=false + reject_code + reject_msg`，同时清理本地配置缓存；非预期异常走接口通用错误响应。

设置 `MEEGLE_AI_HANDOFF=disabled` 可在当前安装环境中硬禁用 Handoff。此时 `availability` 和参数合法的 `create-link` 都会返回 `available=false`、`reject_code=LOCAL_DISABLED` 及仅用于展示的 `reject_msg`，不要求登录、不读取 availability 缓存，也不调用 Handoff API。未设置或值不是 `disabled` 时保持原有的服务端控制行为。本地门禁只能关闭功能，不能绕过服务端业务开关、权益或个人偏好将功能强制打开。

| 命令 | 说明 |
|------|------|
| `ai-handoff availability` | 检查业务开关、灰度、AI 助手权益、个人偏好和链接服务可用性 |
| `ai-handoff create-link` | 根据必填的 `--query` 和可选、可重复的类型化 `--related-context` JSON 对象生成 AI 助手链接 |

```bash
meegle ai-handoff availability --format json

MEEGLE_AI_HANDOFF=disabled meegle ai-handoff availability --format json

meegle ai-handoff create-link --params '{
  "query": "总结风险并给出下一步行动建议",
  "related_context": [{
    "type": 3,
    "work_item": {
      "project_key": "PROJ",
      "work_item_type_key": "story",
      "work_item_id": "123"
    }
  }]
}' --format json

meegle ai-handoff create-link --help
meegle inspect ai-handoff create-link
```

每个 `related_context` 元素必须设置 `type`，并且只设置一个与类型匹配的 payload。Facade 契约只使用业务标识，不对外暴露 AI 服务的通用 `key`；只有转换为内部 `query + entities` 契约时才补齐该字段：

| Type | Payload | 必填字段 | 可选字段 |
|------|---------|----------|----------|
| `1` Project | `project` | `project_key` | — |
| `3` WorkItem | `work_item` | `project_key`、`work_item_type_key`、`work_item_id` | — |
| `4` View | `view` | `project_key`、`view_id` | `work_item_type_key` |
| `5` MeasureChart | `measure_chart` | `project_key`、`chart_id` | — |

上下文类型 `2` 是 IDL 为当前暂不支持的 WorkItemType 上下文保留的枚举值，请勿使用或复用。

每次尝试都有独立的超时保护，可重试的传输失败（超时、HTTP 5xx/429、网络错误）会以指数退避加抖动的方式最多重试 3 次。`create-link` 会携带一个稳定的幂等键，并在这些重试中保持不变，因此重试不会创建第二条链接。策略、参数校验和 4xx 错误会快速失败，不做重试。Facade 返回的参数错误信封会映射为 `HANDOFF_API_INVALID_PARAM` 且 `retryable=false`，包括 query 或 context 数量超过协商上限的情况。CLI 不暴露 Facade 内部的 biz error id、cause 或 chain，只返回简洁消息，并建议通过 `ai-handoff availability` 查看当前限制。

### preference — 个人偏好

Handoff Suggestions 偏好存储在服务端统一用户偏好服务中，不接收项目或租户参数；不存在用户覆盖值时默认 `auto`。通用偏好写接口使用 `preferences` 列表，当前 item 的 `type=handoff_suggestions`，payload 为 `{"mode":"off|ask|auto"}`；成功仅表示写入完成。读取当前配置统一走 CLI config 探测接口。模式写入成功后会失效本地配置缓存，使变更在下次探测时生效。

| 命令 | 说明 |
|------|------|
| `preference handoff auto` | 自动展示 AI Handoff 推荐 |
| `preference handoff ask` | 展示 AI Handoff 推荐前先询问 |
| `preference handoff off` | 关闭 AI Handoff 推荐 |

使用 `meegle preference handoff --help` 查看模式行为，使用 `meegle inspect preference handoff auto`（或 `ask` / `off`）查看命令级参数说明。

在偏好服务提供原子 unset 能力前，MVP 不开放 `reset`。

### auth — 认证域

| 命令 | 说明 |
|------|------|
| `auth login` | 登录（浏览器或 `--device-code`） |
| `auth logout` | 登出 |
| `auth status` | 查看登录状态（会向服务端发一次校验请求，确认 token 真实可用） |

### config — 配置域

| 命令 | 说明 |
|------|------|
| `config init` | 初始化配置 |
| `config show` | 查看当前配置 |
| `config set` | 设置配置项 |
| `config get` | 读取配置项 |
| `config profile create\|list\|use\|current\|delete` | 管理多环境 profile |

### url — URL 解析

离线、纯本地的 URL 解析工具，不发起任何网络调用。Skill 或 pipeline 解析飞书项目/Meegle URL 时优先走本命令，拿 `url_kind` 做分支，避免从原始路径猜字段。

| 命令 | 说明 |
|------|------|
| `url decode --url <URL>` | 将 URL 解析为 `url_kind` + `simple_name` / `work_item_type` / `work_item_id` / `view_id` / `chart_id` / `query` / `redirected_from` 等字段；未识别的 URL 返回 `url_kind: "unknown"`。 |

### 其他命令

| 命令 | 说明 |
|------|------|
| `version` | 输出 CLI 版本号（`meegle --version` 是别名） |
| `inspect [command]` | 列出可用业务命令或查看命令参数 |
| `completion bash\|zsh\|fish` | 生成 Shell 补全脚本 |
| `completion install` | 自动安装 Shell 补全 |

## 常用示例

### 查看待办

```bash
# 本周待办
meegle mywork todo --action this_week --page-num 1

# 已办事项
meegle mywork todo --action done --page-num 1

# 逾期事项
meegle mywork todo --action overdue --page-num 1
```

如果 `mywork todo` 返回 `get action info fail`，先刷新命令元数据：
`meegle --refresh mywork todo --action this_week --page-num 1`。如果账号同时属于多个工作区，
请显式传入工作区 key：
`meegle mywork todo --action this_week --page-num 1 --asset-key Asset_xxx`。

### 查询工作项

```bash
# 查看工作项概况
meegle workitem get --work-item-id 12345

# 查看工作项的节点详情
meegle workflow get-node --work-item-id 12345 --need-sub-task
```

### 批量读取工作项

`workitem +batch-get` 会对每个 ID 分别调用 `workitem get` 并把结果聚合成一条响应。
共享 flag（如 `--project-key`）会应用到每一次 per-item 调用上。命令以 `+` 开头，
表示它是客户端侧的场景/语法糖命令，CLI 在 `get` 之上组合出批量语义，没有对应的
单一后端接口。

```bash
# 在一次调用里传入逗号分隔的多个 ID
meegle workitem +batch-get --project-key PROJ --work-item-ids "12345,12346,12347"

# 从文件读取 ID（每行一个，以 '#' 开头的行视为注释）
meegle workitem +batch-get --project-key PROJ --ids-file ./ids.txt

# 每个 item 输出一行 JSON，summary 作为最后一行
meegle workitem +batch-get --project-key PROJ --work-item-ids "12345,12346" -o ndjson
```

响应结构（JSON）：

```json
{
  "summary": { "total": 3, "succeeded": 2, "failed": 1 },
  "results": [
    { "work_item_id": 12345, "data": { /* ... */ } },
    { "work_item_id": 12346, "data": { /* ... */ } },
    { "work_item_id": 12347, "error": { "code": "...", "message": "..." } }
  ]
}
```

约束：单次调用最多 200 个 ID，固定 3 worker 并发。部分失败**不会**中断整批——
请通过 `summary.failed` 或 per-item 的 `error` 字段判断；服务端返回 401 会终止整批。

### 创建工作项

```bash
# 通过 --params 传 fields[]
meegle workitem create --project-key PROJ --work-item-type story \
  --params '{"fields":[
    {"field_key":"name","field_value":"优化登录流程"},
    {"field_key":"priority","field_value":"P1"}
  ]}'

# 复杂字段值（数组、嵌套 JSON）也走 --params
meegle workitem create --project-key PROJ --work-item-type story \
  --params '{"fields":[
    {"field_key":"name","field_value":"排期任务"},
    {"field_key":"schedule","field_value":[1722182400000,1722355199999]}
  ]}'
```

### 修改字段

```bash
# 修改工作项名称
meegle workitem update --work-item-id 12345 \
  --params '{"fields":[{"field_key":"name","field_value":"新标题"}]}'

# 同时修改多个字段
meegle workitem update --work-item-id 12345 \
  --params '{"fields":[
    {"field_key":"name","field_value":"新标题"},
    {"field_key":"priority","field_value":"P0"}
  ]}'
```

### 附件上传 / 下载

`attachment` 域把飞书项目的两段式附件协议拆成两层暴露：

- **基础命令**（`attachment prepare-upload` / `attachment prepare-download`）
  返回带签名的 URL 预处理结果——适合自己写脚本做 HTTP 传输或调试分片计划。
- **快捷命令**（`attachment +upload` / `attachment +download`）把基础预处理与
  签名后的对象存储 HTTP POST/GET 在客户端组合成端到端流程。`+` 前缀表示这是
  场景命令——CLI 在客户端把预处理输出与字节传输串起来。

`--resource-type` 告诉后端这次上传/下载是给什么场景用：

| `--resource-type` | 用途 |
|-------------------|------|
| `15` | 工作项附件字段 |
| `16` | 工作项富文本字段里的图片 |
| `13` | 评论附件 |
| `14` | 评论正文里的图片 |

**上传作用域**：每次上传需要 `--work-item-id` 或 `--work-item-type` 之一。
**只要工作项已经存在，就优先用 `--work-item-id`**（update / comment 场景）；
只有创建时带附件这种"工作项还不存在"的场景才用 `--work-item-type`。两者都传时，
`--work-item-id` 胜出，`--work-item-type` 被静默丢弃。

```bash
# 为工作项附件字段上传文件 (resource-type 15)
meegle attachment +upload ./a.pdf \
  --resource-type 15 \
  --project-key PROJ --work-item-id 12345 --field-key files_field

# 创建时带附件场景 —— 工作项还不存在，用 --work-item-type
meegle attachment +upload ./a.pdf \
  --resource-type 15 \
  --project-key PROJ --work-item-type story --field-key files_field

# 为富文本字段上传图片 (resource-type 16)
meegle attachment +upload ./diagram.png \
  --resource-type 16 \
  --project-key PROJ --work-item-id 12345 --field-key spec_field

# 为评论上传附件 (resource-type 13)
meegle attachment +upload ./report.pdf \
  --resource-type 13 \
  --project-key PROJ --work-item-id 12345

# 为评论上传图片 (resource-type 14)
meegle attachment +upload ./screen.png \
  --resource-type 14 \
  --project-key PROJ --work-item-id 12345

# 下载：把其他命令响应里的 opaque file_url 直接传进来。
URL=$(meegle workitem get --project-key PROJ --work-item-id 12345 \
        --fields files_field --format json \
      | jq -r '.fields.files_field[0].url')
meegle attachment +download "$URL" \
  --project-key PROJ --work-item-id 12345 \
  --output ./local.pdf --overwrite
```

**完整性校验（`+download`）**：`+download` 会对下载的文件做一次额外的完整性校验，
若校验失败或无法校验则中止下载、不写任何文件。校验不通过时返回
`CLIENT_FILE_SIGN_MISMATCH` 错误（无法校验时为 `CLIENT_FILE_SIGN_UNVERIFIED`）；
两者都是临时问题，重试即可。

要为 MCP 和文件请求设置环境路由，请配置 [`routing_headers`](#路由-header)。
下载 GET 也会使用当前 profile 的普通自定义 Header，并提前剥除凭证 Header。

`+upload` 输出 JSON 对象，包含 file_token 与文件元信息：

```json
{
  "file_token": "...",
  "file_url": "https://...",
  "name": "a.pdf",
  "size": 12345,
  "mime_type": "application/pdf"
}
```

要把结果拼到下游命令里，用 `jq` 或脚本语言提取所需字段：

```bash
# 评论附件 —— comment add 直接接收 file_token
TOKEN=$(meegle attachment +upload ./report.pdf --resource-type 13 \
        --project-key PROJ --work-item-id 12345 | jq -r '.file_token')
meegle comment add --work-item-id 12345 --content "看附件" --file-token "$TOKEN"
```

**字段级回灌格式**（拼接 `--fields` 时参考）：

- **工作项附件字段** (`--resource-type 15`) —— `field_value` 是 JSON *字符串*，
  解析后是 `[{"name","type","size","fileToken"}]`。注意：`fileToken` 是驼峰（其他
  后端字段都是蛇形），`size` 是字符串不是数字。
- **富文本字段 / 评论图片** (`--resource-type 16` / `14`) —— 图片用
  `![name](file_url) <!-- file_token -->` 的 markdown 嵌入。
- **评论附件** (`--resource-type 13`) —— `comment add --file-token` 直接接收
  `file_token`。

### MQL 搜索

```bash
# 查询空间下的 P0 需求
meegle workitem query --project-key PROJ \
  --mql "SELECT \`name\`, \`priority\` FROM \`空间名\`.\`需求\` WHERE \`priority\` = 'P0'"
```

### 查看排期

```bash
# 查看团队成员排期
meegle workhour list-schedule --project-key PROJ \
  --start-time 2026-03-01 --end-time 2026-03-31 \
  --user-keys "张三,李四,王五"
```

### 查看用户信息

```bash
meegle user search --user-keys "张三,李四" --project-key PROJ
```

## 参数传递

### 基本 flag

每个命令的参数通过 `--flag-name` 传递：

```bash
meegle workitem get --work-item-id 12345 --project-key PROJ
```

一次调用如果缺少多个必填 flag 或位置参数，CLI 会按命令定义顺序在同一个
`CLIENT_MISSING_REQUIRED` 错误中列出全部缺失项；只缺一个输入时仍保留原有单数文案。

```text
$ meegle workflow list-state-transitions --project-key demo --work-item-id 1 --dry-run
missing required parameters: --user-key, --work-item-type
```

必填参数、附件快捷命令和批量命令的错误建议使用当前 CLI 名称；未提供产品名称时回退为 `meegle`。

### --set key=value（通用）

`--set` 是普通 flag 的**替代写法**，只影响**顶层参数**。当推断出的值类型与命令 schema 一致时，`--set key=value` 等价于 `--key value`。它适合在脚本里使用统一的 key=value 语法，或通过 dot-path 写嵌套顶层对象。合法 JSON 数字会作为精确数字保留（包括大整数、高精度小数和指数形式），`true` / `false` 会转为布尔值，其他值保持字符串。

```bash
# 下面两种等价：
meegle mywork todo --action this_week --page-num 1
meegle mywork todo --set action=this_week --set page_num=1

# 精确保留的 JSON 数字，不经过 float64 或 int64 转换：
--set work_item_id=9007199254740993

# 不是合法 JSON 数字，因此保持字符串 "01"：
--set external_id=01

# dot-path 嵌套（Meegle 很少用到，但支持）：
--set extra.flag=true          # 变成 {"extra":{"flag":true}}
```

无论通过具名 flag、`--params` 还是 `--set` 提供，接口 schema 声明的标量数字参数都会使用相同的精确表示：`number` 接受任意合法 JSON 数字；`integer` 还要求值在数学上为整数，但不受 Go `int64` 范围限制。schema 要求标量数字或整数时，`+1`、`01` 等非 JSON 数字写法以及非数字 JSON 值会在请求发出前被拒绝。分页序号等明确的 CLI 控制参数仍会按需要做范围校验。

`--set` 只写**顶层参数**，**不会**写到工作项的 `fields[]`。写 `fields[]` 请用 `--params '{"fields":[...]}'`（见下）。

### --params JSON

`--params` 接收一个 JSON 对象，**每个顶层 key 都会作为 CLI flag 合并进来**。
顶层 key 可使用 MCP 参数的 `snake_case` 名称或 CLI flag 的 `kebab-case` 名称；
它必须是当前命令的合法参数，而不是一份自由结构的载荷。

```bash
# 下面两条等价：
meegle workitem get --work-item-id 12345 --project-key PROJ
meegle workitem get --params '{"work_item_id":12345,"project_key":"PROJ"}'
```

什么时候用 `--params`：

- 值是嵌套对象或数组（`fields[]`、`schedule{}`），直接写 flag 太别扭
- 想一次性批量传多个参数，或者从文件加载载荷（见下方 `@file.json`）

必填的顶层参数也可以通过 `--params` 提供，效果等价于直接传入对应的 flag。

```bash
meegle workitem create --project-key PROJ --work-item-type story \
  --params '{"fields":[{"field_key":"name","field_value":"标题"}]}'
```

#### 常见误用：不是所有名字都是顶层 flag

有些**看起来像**顶层字段的值，其实是工作项的字段值，必须包在 `fields[]`
里，而不是放在顶层。比如 `workitem update` 时，`priority` 属于工作项字段，
不是命令的 flag：

```bash
# ❌ "priority" 不是 workitem update 的合法 flag —— CLI 会在 stderr 输出 warning，后端忽略
meegle workitem update --work-item-id 12345 --params '{"priority":"P1"}'

# ✓ 字段值要包在 fields[] 里
meegle workitem update --work-item-id 12345 \
  --params '{"fields":[{"field_key":"priority","field_value":"P1"}]}'
```

不在工具声明 flag 列表里的顶层 key，在 `--dry-run` 输出里会以
`validation.unknown_params` 列出，运行时则会向 stderr 打一行
warning。它们仍然会被原样转发给后端（防止本地工具 schema 缓存陈旧
误判，需要时用 `--refresh` 刷新）。

通过 `meegle workitem meta-fields --project-key PK --work-item-type TK`
查询某种工作项类型下合法的 `field_key`。

#### 从文件读取（`@file.json`）

Windows 上内联 JSON 体验很糟：CMD 必须把 `"` 写成 `\"`，PowerShell 把转义反斜杠传给原生命令时还会再吞一层。给 `--params` 加 `@` 前缀即可改为从文件读取，macOS、Linux、Windows 各种 shell 都能一致工作：

```bash
# body.json:
# {"fields":[{"field_key":"name","field_value":"优化登录流程"}]}

meegle workitem create --project-key PROJ --work-item-type story \
  --params @body.json

# 绝对路径同样支持
meegle workitem update --work-item-id 12345 --params @/tmp/patch.json

# PowerShell 用法相同，无需任何转义
meegle workitem create --project-key PROJ --work-item-type story --params '@body.json'
```

读取走系统默认编码，相对路径与绝对路径都接受。文件不存在会返回 `PARAM_INVALID`；文件内容不是合法 JSON 会返回 `INVALID_PARAMS_JSON`。

### 文件输入与指定字段落盘

`--input-file @request.json` 将一个 UTF-8 JSON **对象**作为业务参数读取，上限 32 MiB。语法错误保留解析原因和字节位置；UTF-8 BOM 会明确拒绝，请保存为无 BOM 的 UTF-8。它与 `--params` 互斥；普通参数覆盖同名顶层字段，`--set` 覆盖文件中的值。文件中不能设置认证、profile、输出格式、文件选项等 CLI 控制参数。现有 `--params @file` 行为保持不变，不递归展开文件内容。`--dry-run` 会预览展开后的参数，其输出可能很大。

`--output-file` 支持单个对象、完整对象数组或重复传入对象。每个对象只接受必填的 `path` 和非空字符串数组 `fields`。不能混用重复选项和数组值。

```bash
meegle <命令> --input-file @request.json \
  --output-file '{"path":"./result.json","fields":["data.items","data.description"]}'

# 多个文件：传入一个数组，或重复选项、每次传一个对象。
meegle <命令> --output-file '[{"path":"./items.json","fields":["data.items"]},{"path":"./description.json","fields":["data.description"]}]'
meegle <命令> \
  --output-file '{"path":"./items.json","fields":["data.items"]}' \
  --output-file '{"path":"./description.json","fields":["data.description"]}'
```

以上为 Shell 示例；SDK 命令字符串应使用其文档规定的双引号及转义语法。相对路径以调用进程的当前目录为基准，SDK 访问的是自身进程的文件系统。输入只支持本地普通文件，不支持 URL、管道和 `-`。输出父目录必须存在，不覆盖已有目标（包括符号链接）。文件系统须支持同目录硬链接以实现不覆盖目标的原子发布。全部输出配置校验后、业务调用前，会对每个不同的目标目录创建临时探针，试写、关闭、硬链接并清理；任何一步失败都拒绝业务调用，且不占用正式目标。预检不能保证之后权限或磁盘状态不变。新文件权限默认为 `0600`（仅当前用户可读写，适用于支持 POSIX 权限的系统）。

字段路径从 CLI 包装前的最终业务结果开始计算，位于结果转换和分页合并之后。例如响应为 `{"data":{"items":[{"id":"123"}],"total":120},"code":0}`，保存 `data.items` 后文件为：

```json
{"data":{"items":[{"id":"123"}]}}
```

Agent 收到已移除文件正文的 JSON：

```json
{
  "data": {"data":{"total":120},"code":0},
  "meta": {"output_files":[{"path":"/absolute/path/items.json","fields":["data.items"],"format":"json"}]},
  "error": null
}
```

原有元数据继续保留。文件始终为 UTF-8 JSON，保留字段名、层级和类型；单字段或 `.txt` 后缀也不会改变格式。`null` 和空值正常保存，返回数据中变空的父对象仍保留。支持对象路径及整个数组字段，不支持数组遍历、通配符和包含点的字面字段名。字段缺失、选择重叠、目标路径重复时报错；同一个文件内相同字段去重。文件保留响应结构，不保证符合其他命令的入参结构。

文件输出固定使用 JSON 并开启统一包装，与 `--select`、非 JSON 格式、`--dry-run` 以及显式 `--envelope=false` 互斥。批量错误、分页续页及截断信息保留现有语义。帮助和版本命令不读写文件；不使用新选项时，输出行为不变。

写入前校验全部字段。每个文件独立原子发布，多个文件**不构成整体事务**。失败时非零退出，通过 stderr 返回 `FILE_OUTPUT_FAILED`、`meta.business_execution`、已完成的 `meta.output_files` 和 `meta.output_failure`（`stage`、`path`）。`business_execution: "completed"` 表示业务执行已返回，不代表批量任务中的每一项都成功。CLI 不自动重试业务操作，也不回退打印大字段。已完成文件在后续失败（包括 stdout 失败）时保留；stdout 写入返回错误时尽可能通过 stderr 报告路径，但断开的管道可能触发 SIGPIPE 直接终止进程，无法保证报告；正常捕获的失败或取消会清理未发布的临时文件。进程被强制终止或断电可能遗留临时文件，不承诺崩溃持久性。

文件输入输出减少 Agent 上下文占用，不绕过网络限制，也不保证恒定内存。普通 MCP 响应仍受 32 MiB 完整响应限制；分页继续在内存中合并。未选择的大字段仍会返回。

### 优先级

当 `--set`、`--params` 和普通 flag 同时使用时：

1. 普通 CLI flag 覆盖 `--params` / `--set` 中同名顶层 key
2. `--set` 覆盖 `--params` 中同名顶层 key

### 数组参数

多个值用逗号分隔：

```bash
--user-keys "张三,李四,王五"
--field-keys "name,status,priority"
```

### 布尔参数

直接加 flag 即为 true，不加即为 false：

```bash
meegle workflow get-node --work-item-id 12345 --need-sub-task
```

## 全局 Flag

| Flag | 缩写 | 说明 |
|------|------|------|
| `--format` | `-o` | 输出格式：`json`（默认）、`table`、`ndjson`、`raw` |
| `--select` | | 字段投影（支持 dot path） |
| `--set` | | 设置嵌套参数（可重复） |
| `--params` | `-P` | 完整 JSON 参数体；以 `@` 开头改为从文件读取（如 `--params @body.json`） |
| `--input-file` | | 从 `@path` 读取一份 UTF-8 JSON 业务参数对象，上限 32 MiB，与 `--params` 互斥 |
| `--output-file` | | 按 `{ "path": "result.json", "fields": ["data.items"] }` 保存字段；支持单对象、数组或重复对象 |
| `--dry-run` | | 只渲染请求，不实际执行 |
| `--envelope` | | 将成功输出包装为 `{data, meta, error}` —— 后端返回 logid 时挂在 `meta.logid` |
| `--verbose` | `-v` | 详细输出 |
| `--profile` | | 指定配置 profile |
| `--refresh` | | 从服务端刷新本地命令缓存（旁路 24 小时缓存） |
| `--auto-paginate` | | 支持顶层游标、嵌套游标和页码分页，自动拉取并合并结果，最多读取 200 页 |
| `--version` | | 输出 CLI 版本号并退出（`meegle version` 的别名） |

`workitem get` 会拼接各页字段，属性和当前节点保留一份快照。游标分页在游标持续推进时会继续读取空页；游标重复、循环，或 `has_more=true` 却缺少续页游标时明确失败。达到 200 页上限时，结果保留续页信息，`--envelope` 元数据包含 `truncated=true`。页码分页仍保留连续 3 个空页停止的保护。

只有作为独立 Flag 时，`--version` 才表示版本别名；如果前面的字符串 Flag 正在等待参数值，字面量 `--version` 会保留为该 Flag 的值。

## 进阶用法

### 输出格式

```bash
# JSON（默认）
meegle workitem get --work-item-id 12345

# NDJSON（适合管道处理）
meegle mywork todo --action this_week --page-num 1 -o ndjson

# 表格
meegle mywork todo --action this_week --page-num 1 -o table
```

### `--select` 字段投影

`--select` 按 `.` 分段做字段投影；数组之后的下一段会对数组中每个元素广播（broadcast）剩余路径，并保留原来的嵌套结构。

| 表达式 | 响应 | 投影结果 |
|---|---|---|
| `list` | `{"list":[{"a":1}], "total":1}` | `{"list":[{"a":1}]}` |
| `list.a` | `{"list":[{"a":1,"b":2},{"a":3,"b":4}]}` | `{"list":[{"a":1},{"a":3}]}` |
| `list.a,list.b` | 同上 | `{"list":[{"a":1,"b":2},{"a":3,"b":4}]}`（多路径按下标合并） |
| `list.work_item_info.work_item_name` | `{"list":[{"work_item_info":{"work_item_name":"x"}}]}` | `{"list":[{"work_item_info":{"work_item_name":"x"}}]}` |
| `nodes.0` | `{"nodes":[{"id":"a"},{"id":"b"}]}` | `{"nodes":{"0":{"id":"a"}}}`（数字段按索引） |

```bash
# 顶层选择
meegle workitem get --work-item-id 12345 --select "id,name,status"

# 跨数组广播 —— 从嵌套记录里提取字段
meegle mywork todo --action done --page-num 1 \
  --select "list.work_item_info.work_item_name,list.state_info.end_state_key_name"

# 顶层元数据 + 广播混合 —— total 和投影后的 list 记录会同时保留
meegle mywork todo --action done --page-num 1 \
  --select "total,list.work_item_info.work_item_name"
```

### 元数据保留

默认渲染下，响应的完整结构在所有 `--format` 中都会保留：列表接口返回的 `{"list":[...], "total":N, "pagination":{...}}` 原样呈现 —— 即使你没有在 `--select` 中点名，`total` / `pagination` 这些元数据字段依然可见。要钻到具体记录就显式用 `--select`（配合上面的广播语法）。`--format table` 和 `--format ndjson` 下，形如 `{"list":[...]}` 的单键包装（没有兄弟元数据）仍然会被无损展开成行展示。

### 通过 `--envelope` 拿到 logid

遇到"返回 success 但实际没生效"、"输出不符合预期"等情况，需要让 oncall
按 logid 反查具体调用时，加上 `--envelope`：

```bash
meegle workflow update-node --work-item-id 12345 \
  --set node_schedule.points=10 --envelope
```

成功输出会被包装为 `{data, meta, error}`，后端返回 logid 时挂在
`meta.logid` 里——把这个 id 交给 oncall 就能在 argos 定位到这次请求。
不加 `--envelope` 时 logid 会被抑制，保持默认输出干净便于管道处理。

AI Handoff 的 Config、Preference、Create Link 响应也会把网关响应头 `x-tt-logid`
写入 `meta.logid`：成功时仅在指定 `--envelope` 后展示，失败时自动进入结构化错误
envelope，无需开启 debug 日志。

直接调用 MCP 工具失败时，`error.retryable` 按后端约定的首段文本
`error=<分类>,message=<文案>,retriable=<true|false>` 保留后端 `retriable`
的值。仅解析完整契约，普通消息中的重试字样及未知结构化字段不作为重试建议。
标记缺失或格式非法时默认 `false`；后端消息和 LogID 保持不变。

没有该工具错误契约的 HTTP 失败、JSON-RPC 协议错误和客户端超时仍返回
`retryable=false`；SDK 命令发现行为保持不变。重试建议不保证业务尚未执行，
也不代表写操作幂等。超时后请先检查操作结果。该字段不增加自动重试，
已有认证刷新行为保持不变。

### Dry Run

有副作用的命令先用 `--dry-run` 预览请求再执行：

```bash
meegle workitem create --project-key PROJ --work-item-type story \
  --params '{"fields":[{"field_key":"name","field_value":"测试"}]}' --dry-run
```

### 命令内省

用 `inspect` 浏览所选 profile 的可用业务命令，查看命令的选项和位置参数。

```bash
# 列出可用业务命令
meegle inspect

# 查看特定命令的参数详情
meegle inspect workitem.create
meegle inspect attachment +upload
```

运行 `meegle inspect --help` 查看 `inspect` 的用法。该帮助支持离线查看。

### 程序化命令字符串

通过 Go 命令字符串 SDK 嵌入调用时，可以用 `\n` 表示换行。例如
`--content "第一段\n\n第二段"` 会把两个段落传给命令。若需要传递字面量
字符 `\n`，请写成 `\\n`；不支持的转义序列会保留反斜杠。

该解码只作用于 `CommandClient.Execute`、`ExecuteCommandString` 等程序化
命令字符串入口。`meegle` 二进制直接接收 shell 解析后的参数数组，因此仍遵循
对应 shell 的引号和转义规则。
供 Facade 远程 RPC 调用的命令字符串 Go SDK 只注册 MCP 动态发现命令。
`ai-handoff`、`preference handoff` 等本地 CLI API 命令只在 npm 分发的
`meegle` CLI 中提供；直接调用 `CallTool` 时也仍然只访问 MCP tool。

## 认证

### 浏览器登录（默认）

```bash
meegle auth login
```

自动打开浏览器完成 OAuth 授权。如果浏览器未打开，终端会显示授权地址，手动复制即可。

在交互式终端中，Linux 的 `DISPLAY` 和 `WAYLAND_DISPLAY` 均为空，或 Linux / macOS 存在 `SSH_CONNECTION` 或 `SSH_TTY` 时，会自动使用 Device Code 登录并提示原因。本机有图形界面时仍使用浏览器登录；非交互式命令仍需显式传入 `--device-code`。

站点明确不支持 Device Code 时，自动选择的登录流程会回退到浏览器登录并提示原因。远程浏览器登录仍需要可访问的浏览器和回调端口转发。显式 `--device-code` 和分阶段登录不会回退；其他失败仍按原样返回。

### Device Code 登录（无浏览器环境）

```bash
meegle auth login --device-code
```

终端显示二维码和授权码，使用手机扫码授权。适用于 SSH 远程服务器等无浏览器环境。

### 其他认证命令

```bash
# 查看登录状态（会向服务端发一次轻量 tools/list 调用校验 token，可作为
# cron 任务的 preflight）
meegle auth status

# 登出
meegle auth logout
```

`auth status` 退出码与 `reason` 字段配合，让 cron / CI preflight 脚本
不用解析人类可读文本即可分支处理：

| 退出码 | `reason` | 含义 | 建议动作 |
|--------|----------|------|----------|
| 0      | —        | 本地有 token 且服务端校验通过 | 继续执行 |
| 1      | `no local token` | 本地无 token | 执行 `meegle auth login` |
| 1      | `token rejected by server` | token 已过期或被撤销（refresh 也救不回来） | 执行 `meegle auth login` |
| 2      | `server unreachable: <err>` | 网络、超时、5xx —— 调用本身失败 | 稍后重试，不要重新登录 |

JSON 输出示例（`auth status --format json`），token 被拒：

```json
{"authenticated": false, "host": "meegle.com", "reason": "token rejected by server"}
```

对于 `meegle auth login` 管理的凭据，共用同一 profile 的多个 CLI 进程会串行执行
token refresh。无效的刷新响应不会覆盖原凭据，旧进程晚到的 401 也不会清除其他进程
刚刷新成功的新 token。

## 配置

### 配置文件

配置存储在 `~/.meegle/config.json`：

```bash
# 初始化配置
meegle config init

# 查看当前配置
meegle config show

# 修改单个配置项
meegle config set host project.feishu.cn

# 查看单个配置项
meegle config get host
```

主要配置项：

| 字段 | 说明 | 示例 |
|------|------|------|
| `host` | 站点域名 | `project.feishu.cn`、`meegle.com` |
| `user_access_token` | 用户访问令牌，支持 `${VAR}` 从环境变量读取 | `${CI_MEEGLE_TOKEN}` |
| `access_token_header` | 自定义承载 token 的 HTTP header 名；置空则用默认的 `Authorization: Bearer <token>` | `x-meegle-auth` |
| `user_agent` | 追加到 `User-Agent` 的 caller 段（形如 `meegle-cli/<ver> <user_agent>`）；支持 `${VAR}` 模板；被环境变量 `MEEGLE_USER_AGENT` 覆盖 | `my-service/1.0` |

### 沙盒 / CI：直接注入环境变量

CLI 会直接读取以下约定名环境变量，无需执行任何 `config set`：

```bash
export MEEGLE_HOST=project.feishu.cn
export MEEGLE_USER_ACCESS_TOKEN=<your-user-token>
export MEEGLE_USER_AGENT=ci-runner  # 可选；追加到 User-Agent，优先级高于 config.user_agent
export MEEGLE_AI_HANDOFF=disabled   # 可选；在本地硬禁用 AI Handoff
meegle workitem get --work-item-id 123
```

各变量可以单独设置。当 `MEEGLE_USER_ACCESS_TOKEN` 设置时，CLI 不访问 keychain，401 错误不会自动 refresh，由调用方自行轮转。仅设置 `MEEGLE_HOST`（不带 token）时仍走 keychain 中存储的凭证。`MEEGLE_AI_HANDOFF=disabled` 只是本地禁用门禁，不修改 profile 配置。

### 自定义 Auth Header

默认情况下 token 通过标准 `Authorization: Bearer <token>` 发送。若后端要求把 token 放到别的 header 里（且不允许带 `Authorization`），用 `access_token_header` 切换：

```bash
meegle config set access_token_header x-meegle-auth
```

或通过环境变量临时覆盖：

```bash
export MEEGLE_ACCESS_TOKEN_HEADER=x-meegle-auth
```

启用后 CLI 会以 `<header>: <token>` 发送裸值（无 `Bearer ` 前缀），并且**完全不发送** `Authorization` header —— 适用于对两种 header 共存敏感的后端。

### 环境变量模板

如果平台使用的环境变量名不是 `MEEGLE_*`，可以在 config.json 中用 `${VAR}` 占位符绑定任意字符串字段，运行时会用同名环境变量的值替换。这样既能避免在 config.json 里明文写敏感值，也能适配不同容器/CI 平台各自的变量命名习惯。

```json
{
  "current": "prod",
  "profiles": {
    "prod":    { "host": "project.feishu.cn", "user_access_token": "${PROD_CI_TOKEN}" },
    "staging": { "host": "staging.feishu.cn", "user_access_token": "${STAGING_CI_TOKEN}" }
  }
}
```

规则：
- 仅识别**整串形态**的占位符。`"${X}"` 会被展开；`"Bearer ${X}"` 按字面量处理，不展开。
- 引用的环境变量未设置或为空时，需要凭证的业务命令会 **fail fast**，错误信息会带上字段路径和变量名；`--help`、`version`、`auth login --help`、`config set` 等自救入口仍可运行，方便修复 profile。
- 当配置了 `user_access_token` 时，它会覆盖 `meegle auth login` 在本地 keychain 里写入的令牌。由于这种模式下没有本地 refresh 能力，服务端返回 401 时需要自行轮转环境变量值。

### 路由 Header

当前 profile 可选配 `routing_headers`，用于 MCP 目录发现、工具调用和附件上传下载。
同一份配置可以同时包含整串 `${VAR}` 模板和固定字符串。

```bash
export MEEGLE_ROUTE=preview-a
meegle config set routing_headers '{"X-Example-Route":"${MEEGLE_ROUTE}","X-Example-Preview":"1"}'
```

CLI 为发往该 profile 的 HTTPS 主机和端口的每个请求及文件分片添加这些 Header。
启用路由后，如果主机覆盖配置将 MCP 请求指向其他 HTTPS 主机或端口，CLI 会报配置错误。
CLI 会逐次检查重定向，跨源跳转时省略这些 Header。请求已设置的同名 Header 优先。
路由配置禁止使用 `Authorization`、`Cookie` 和当前配置的凭证 Header。
目录发现和 `meegle inspect` 按解析后的路由共用缓存。

### 多环境 Profile

支持管理多个环境配置（不同站点、不同账号），每个 profile 独立存储 host 和认证信息。

```bash
# 创建新环境（交互式引导 host 选择 + 登录）
meegle config profile create staging

# 查看所有环境
meegle config profile list

# 切换默认环境
meegle config profile use staging

# 查看当前环境
meegle config profile current

# 临时使用其他环境（不改变默认）
meegle mywork todo --action this_week --page-num 1 --profile staging

# 删除环境
meegle config profile delete staging
```

## 企业 CLI 扩展

源码内的产品装配可以独立选择目录、业务客户端、文件客户端、普通命令、shortcut 和已有结果转换。这些接口位于 `internal/products/meegle`，供同一 Go Module 内的产品使用；外部 Go Module 继续使用公开扩展包。普通必填参数、附件和批量错误建议，以及后端错误中替换工具名的命令文本，使用当前 CLI 名称，缺失时回退 `meegle`。显式批量帮助描述绑定工具，不假设 Meegle 命令路径。普通 MCP 命令使用已注入的业务和文件客户端。产品可以按需传入 CLI API runtime、上下文装饰器和执行生命周期钩子；CLI API 命令需要对应 runtime，未传入钩子时沿用既有行为。可选的结构化工具错误映射在组合命令处理失败调用之前执行；返回 nil 时保留原始错误。每次执行创建新的 App，顺序复用可能残留 flag 值。详见[装配契约](./docs/design/CLI-EXTENSION-ARCHITECTURE.md#显式产品装配)。

企业可以直接依赖本 Go Module，注册可信的进程内适配器并构建自己的 `meegle` 二进制，无需修改官方仓库。V1 提供三个扩展点：

- `extension/credential` 选择账号，并提供现有的 Meegle 用户 Token。已知的本地/自救命令在启动时不会调用 Credential Provider，因此慢 OIDC Provider 不会阻塞帮助、版本、配置修复、补全、URL 解析或扩展诊断；需要身份的命令仍会解析 Provider，任何 Provider 错误都会 fail-closed。
- `extension/transport` 观察或阻断 CLI HTTP 请求，同时保留重定向和 TLS 防降级约束。Provider 和 Hook 回调有 30 秒安全超时，但真实 MCP、OAuth 和附件请求继续使用调用方 Context 与原 HTTP Client timeout，因此启用扩展不会截断大文件上传下载或慢服务端操作；可信的进程内前置 Hook 会看到注入凭证后的真实请求，技术上可以修改认证 Header，CLI 不提供进程内隔离也不会冻结 Header 值；后置 Hook 只接收 `Body=http.NoBody`、TLS 状态也已复制的隔离元数据快照，阻塞的 Hook 不会消费、占住或修改真实响应流；携带默认 Bearer 或自定义 Token Header 的 MCP 请求都保留 10 跳上限，且不会被重定向到原始精确 origin 之外。
- `extension/platform` 观察、包装或限制静态命令和 MCP 动态发现命令。插件元数据/Install 和每个 Startup Hook 都有两秒安全边界；fail-open 插件超时后跳过，fail-closed 会终止 CLI，迟到注册会被忽略。Restrict 插件必须 fail-closed；手写插件如果同时声明 `Restricts=true` 和 `FailurePolicy=FailOpen`，CLI 会启动失败，不会静默跳过策略。

本模块内的产品可通过 `NewProductApp` 显式装配命令注册器、业务客户端及文件客户端。产品自行提供命令定义、shortcut 绑定、身份及可选生命周期 Hook；官方 CLI 保持既有默认行为。业务请求发送可以独立于文件字节传输接入其他后端，发送实现负责其 HTTP 安全策略。

显式产品的 MCP 请求前钩子失败时停止发送，并返回结构化错误。结果钩子失败时，错误的 `meta.receipt` 保留已取得的后端回执，同时保留 LogID、设置 `retryable=false`，执行后的关闭钩子仍运行，业务请求不重发。

显式产品的请求 Sender 发生 error 类型的 panic 时，保留根因供安全的 `errors.Is` / `errors.As` 匹配，使取消和超时仍可被识别，panic 细节不进入公开输出。MCP 工具调用超时仍不可直接重试，再次提交前应先核对操作结果。

企业插件声明 `RequireCLI` 时，入口应调用 `cmd.ExecuteWithVersion(version)`；`cmd.Execute()` 仍是兼容的默认入口。本 Go Module 内的独立产品使用 `cmd.ExecuteWithAppFactory(version, private.NewApp)` 显式绑定私有 App，共用信号处理和退出语义。每次执行接收独立的 Context、版本和参数，并创建新的 App；产品要求禁用官方诊断时，在进入执行器前设置进程级 `MEEGLE_TELEMETRY=disabled`，保存的官方设置不变。`dev` 构建会按设计拒绝版本约束，兼容性错误会提示改用 `ExecuteWithVersion`，不会绕过 fail-closed 校验。扩展在编译时链接，不支持运行时下载插件；SDK 也不会加载 CLI 的全局扩展注册表。完整用法见[扩展示例](./examples/README.md)和[架构契约](./docs/design/CLI-EXTENSION-ARCHITECTURE.md)。

扩展版二进制可通过 `meegle extension doctor|credentials|transport|plugins|policy|discovery` 查看脱敏后的诊断信息。Credential 与 Transport 诊断会区分 `not-evaluated`、`active`、`failed`，离线诊断不会为了显示状态而重新调用 Provider。Restrict 同样治理这些命令；需要保留排障入口时，readonly Allow 列表应包含 `extension/**`。
Policy 拒绝遵循显式结构化输出格式，并使用稳定错误码 `CLIENT_COMMAND_DENIED`。CLI App 构造前发生的 Credential 与 Platform 失败也遵循显式 JSON/NDJSON 输出，分别暴露 `CLIENT_CREDENTIAL_RESOLUTION_FAILED` 或 `CLIENT_EXTENSION_INSTALL_FAILED`，不会退化成纯文本。
扩展回调返回的 error 和 panic 值会留在受保护的 Go 错误链边界内；自定义 `Is`、`As`、`Unwrap`、`Error` 或错误载荷方法不能让 CLI 崩溃，panic 细节也不会进入公开输出。扩展仍属于进程内可信代码，实现方应返回普通且遵守 Context 的错误。
所有 JSON-RPC 响应都会在解码前限制大小：`tools/list` 每次响应上限为 8 MiB，其他调用每次响应上限为 32 MiB。工具发现会原样传回 `nextCursor` 继续翻页，空页带游标时也会继续，并保留工具顺序和单工具 Schema 诊断。分页发现最多允许 2048 个工具、256 页及累计 8 MiB 的 result JSON；非法或重复游标、请求失败、取消和超限均会使发现失败，不会缓存部分目录。单页发现保留原有行为和数量超限诊断；已有的缓存回退规则继续适用。
新增工具采用 `resource__method` 名称时，使用 `--refresh` 刷新命令目录后可生成 `meegle resource method`。两段原样保留：均以 ASCII 英文字母开头，可包含字母、数字、单下划线或连字符，且必须恰好有一个 `__` 分隔符。已有内置映射与 metadata 映射保持兼容。冲突 metadata、非法定义、保留路径和重复路径会被单项隔离并提供诊断；仅大小写不同的资源组冲突也会被拒绝。只注册所选目录中的工具，调用保留原始完整工具名称。名称解析能力本身不新增导出操作。公开 CLI 的缓存行为保持不变：服务端返回空目录时保留最近可用缓存；成功返回非空目录时按新目录移除已删除命令。

动态发现支持 `"type": ["string", "null"]` 这类 nullable JSON Schema，并在 CLI/SDK 中按其非 null 类型注册参数。包含多个非 null 类型的 union 会被单项隔离，并输出稳定的 `unsupported_schema_union` 诊断，不影响其他工具。

### 产品定制边界

产品专属 CLI 应优先在自身可执行入口和产品装配层实现行为，复用已有装配机制及 Credential、Transport、Platform 扩展。只有这些机制无法满足明确需求时，才修改公共层。

- 公共入口包、框架、运行时、公开扩展和开源 CLI 不得依赖私有产品模块，也不得加入其专属凭据、命令或默认配置。
- 修改公共层的 PR 必须说明能力缺口、私有层实现和既有扩展为何不能满足、公共层改动为何必要，以及受影响产品和兼容性证据。
- 必要的公共能力应保持通用，由产品显式启用，保留开源 CLI 的默认行为；不为假想产品增加抽象。
- 同时验证公开 CLI 的兼容性和私有产品的目标行为。涉及依赖或发行时，还需核对公开入口依赖图和导出产物；私有产品详情不得进入公开文档和发行说明。

## 失败命令诊断

Meegle CLI 默认开启失败命令诊断。首次运行及告知内容更新时，会向 stderr 输出一次当前版本的告知并保存记录，包括 CI、Agent 和输出重定向等非交互环境；stdout 保留给命令结果。告知成功输出并保存后，会按策略采集最终执行失败的根命令诊断；V1 不采集成功命令。

诊断信息包括命令与选项名称（不含值）、失败阶段和错误码、客户端版本与系统信息、发生时间、耗时及请求关联标识。诊断事件不包含参数值、凭据、文件路径、业务正文、请求/响应 Body 或原始错误文本。

服务端会根据可用的认证信息关联账号及租户标识，并可结合已有业务请求日志定位相关账号和目标空间，用于排查故障。因此，诊断信息并非匿名数据；诊断事件不包含参数值，不代表已有业务请求日志中没有相关信息。

前台命令筛选诊断事件后，交给独立维护进程。后台不扫描历史事件即可完成单条入队，再按原有条件进行清理、策略刷新与上报。前台不等待队列锁、序号锁、事件写盘或网络投递；命令返回不代表事件已经入队。有效策略最多每 12 小时刷新一次；刷新不健康时每 1 小时重试。待上报事件按 profile + host 隔离，后台按 7 天、1000 条、5 MiB 的全局限制清理过期和最旧事件；维护运行前允许临时超限。当前 profile/host 有积压时，后续命令最多每分钟触发一次全局清理，不依赖凭证，也不受上报一小时重试间隔限制。上报冷却期间仍可记录新错误，但不会因此重试网络请求。策略到期也会触发维护；切到空队列本身不会触发其他 profile 的清理。CLI 退出后没有常驻守护进程。

事件、序号计数器和告知标记通过临时文件写入并改名保存，不强制将数据及其目录同步到物理磁盘。完成写入的内容在写入进程退出后仍可读取，但断电或操作系统崩溃时，最近事件可能丢失，序号和告知标记可能回退。序号回退可能影响恢复后的队列顺序；告知标记丢失时，必须再次告知才可采集。告知标记独立于采集开关保存；策略、采集开关及用户开关版本仍保留可靠落盘的同步。采集仅尽力完成：后台启动失败、磁盘错误、长时间争用或后台进程被终止时可能漏收，但不改变命令输出和退出码。启动后台进程和读取本地配置仍有开销，不承诺严格的实时耗时上限。关闭再开启后，延迟事件不能沿用旧的用户开关版本入队。

诊断记录失败所在的流水线阶段。收到合法上报响应后，只保留返回的失败事件 ID；响应非法或请求失败时保留整批。

队列跟随最终解析出的 profile 和 host，包括凭证扩展选择的账号。后台只投递凭证来源（来源类型、provider 和认证头）匹配的事件；身份未确定或来源不匹配的事件保留到队列保留上限。诊断功能不持久化 Token，后台投递也不刷新存储中的 Token。

本地开关：

```bash
meegle telemetry disable  # 同时清空待上报队列
meegle telemetry enable
meegle telemetry status   # 默认输出 {"enabled": true} 或 {"enabled": false}
```

执行 `meegle telemetry disable` 会关闭后续诊断上报，并清空本地待上传队列；不会删除已上传的诊断数据，也不会关闭正常业务请求的服务端日志记录。本地队列的 7 天保留上限不代表服务端诊断数据或业务日志的保存期限。

显式执行 `enable` 时，如果尚未完成当前版本的告知，会先输出并保存告知，再开启本地开关；告知输出或保存失败时返回错误，不提示开启成功。`status` 仅返回当前是否允许采集，综合本地开关、告知记录、环境变量和当前 profile/host 的本地策略快照判断，不查询凭证或联网刷新策略；支持 `--format json|table|ndjson`（或 `-o`）。`enabled=true` 不代表某条诊断已经上传成功。

设置 `MEEGLE_TELEMETRY=disabled` 可在当前环境关闭，并跳过自动告知；显式 `enable` 仍可完成告知和开启本地开关，但不会覆盖该环境变量或远端策略的限制。CLI 端到端事件与 MCP 服务端埋点彼此独立；存在后端 `logid` 时，只把它作为结构化关联字段。

## 常见问题

### 命令列表为空

CLI 启动时会从服务端获取可用命令列表。如果网络不通或未登录，动态命令不会注册。请先确保已登录：

```bash
meegle auth login
```

命令列表会自动缓存，过期后在后台静默刷新，不影响使用。
当服务端命令发现失败且没有可用缓存时，`auth`、`config`、`inspect`、`completion`、`url` 等本地命令仍会正常启动；动态业务命令会返回 `TOOL_DISCOVERY_FAILED` 服务端错误，直到网络恢复。

## 安全与风险提示

本工具被设计为可由 AI Agent 调用来自动化 Meegle 操作，这本身就带有模型幻觉、执行不可控、提示词注入等固有风险。一旦你授予了 Meegle 访问权限，Agent 就会在授权范围内以你的用户身份行事，可能完成字段更新、状态流转、工作项创建等高影响操作，使用前请充分评估。

推荐的风险控制手段：

- 有副作用的命令先用 `--dry-run` 预览请求再正式执行
- 给 Agent 专用 profile（`meegle config profile create`），便于单独审计和吊销
- CI 或共享环境优先使用短期环境变量 token（`MEEGLE_USER_ACCESS_TOKEN`），401 时自行轮换；不要放松默认安全设置

使用本工具即视为你自愿承担由此带来的全部相关责任。

## Star History

[![Star History Chart](https://api.star-history.com/svg?repos=larksuite/meegle-cli&type=Date)](https://star-history.com/#larksuite/meegle-cli&Date)

## 贡献

欢迎社区贡献。Bug 反馈或功能建议请提 [Issue](https://github.com/larksuite/meegle-cli/issues) 或 [Pull Request](https://github.com/larksuite/meegle-cli/pulls)。对于较大改动，建议先通过 Issue 讨论。

## License

本项目基于 **MIT 许可证** 开源。

该软件运行时会调用 Lark/飞书开放平台的 API，使用这些 API 需要遵守如下协议和隐私政策：

- [飞书用户服务协议](https://www.feishu.cn/terms)
- [飞书隐私政策](https://www.feishu.cn/privacy)
- [飞书开放平台应用服务商安全管理规范](https://open.feishu.cn/document/uAjLw4CM/uMzNwEjLzcDMx4yM3ATM/management-practice/app-service-provider-security-management-specifications)
- [Lark User Terms of Service](https://www.larksuite.com/user-terms-of-service)
- [Lark Privacy Policy](https://www.larksuite.com/privacy-policy)


