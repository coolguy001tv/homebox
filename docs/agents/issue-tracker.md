# Issue tracker：GitHub

本仓库的 issue 和 spec 存放在 GitHub Issues 中。所有操作均使用 `gh` CLI。

## 约定

- **创建 issue**：`gh issue create --title "..." --body "..."`。多行正文使用 heredoc。
- **读取 issue**：`gh issue view <number> --json number,title,body,labels,comments`。
- **列出 issue**：`gh issue list --state open --json number,title,body,labels,comments --jq '[.[] | {number, title, body, labels: [.labels[].name], comments: [.comments[].body]}]'`，并酌情使用 `--label` 和 `--state` 过滤。
- **将 issue 设为父 issue 的子 issue**：`gh issue create --parent <parent> ...`，或随后用 `gh issue edit <parent> --add-sub-issue <child>`（`gh` 2.94+）。较旧版本的 `gh`：`gh api --method POST repos/<owner>/<repo>/issues/<parent>/sub_issues -F sub_issue_id=<child-db-id>`（数据库 ID，见下方**阻塞关系**）。若子 issue 不可用，在子 issue 正文顶部写 `Part of #<parent>`。
- **阻塞关系**：使用 GitHub 原生的 issue dependencies，这是规范且可在 UI 中看到的表示方式。使用 `gh issue create --blocked-by <n>,<n> ...` 或 `gh issue edit <child> --add-blocked-by <blocker>`（`gh` 2.94+）添加依赖边。较旧版本的 `gh`：`gh api --method POST repos/<owner>/<repo>/issues/<child>/dependencies/blocked_by -F issue_id=<blocker-db-id>`，其中 `<blocker-db-id>` 是 blocker 的数字**数据库 ID**（`gh api repos/<owner>/<repo>/issues/<n> --jq .id`，不是 `#number` 或 `node_id`）。若依赖功能不可用，退回到在子 issue 正文顶部写 `Blocked by: #<n>, #<n>`。当所有 blocker 都关闭时，ticket 才算 unblocked。
- **统计未关闭的 blocker**：`gh api repos/<owner>/<repo>/issues/<n> --jq .issue_dependencies_summary.blocked_by`（只统计未关闭的 blocker；0 表示可以开始）。`gh issue view <n> --json blockedBy` 也会列出已关闭的 blocker，因此需要过滤：`--jq '[.blockedBy.nodes[] | select(.state == "OPEN")] | length'`。
- **在 issue 下评论**：`gh issue comment <number> --body "..."`
- **添加 / 移除标签**：`gh issue edit <number> --add-label "..."` / `--remove-label "..."`
- **关闭 issue**：先用 `gh issue comment <number> --body "..."` 发布说明，再用 `gh issue close <number>` 关闭。对于已关闭的 issue，`gh issue close --comment` 会丢失评论但仍以 0 退出。

从 `git remote -v` 推断仓库；在 clone 内运行 `gh` 时会自动完成。

只将 issue 提交到用户自己的仓库。除非用户拥有 `mattpocock/skills`（这些 skill 来源的仓库），否则绝不要向其提交 issue。在 fork 中，`gh` 可能默认指向 upstream 父仓库，所以在会话中第一次执行 `gh issue create` 之前，先用 `gh repo view --json nameWithOwner` 检查目标仓库；如果不是用户自己的仓库，先与用户确认。

## 将 PR 作为 triage 入口

**PR 作为请求入口：否。** _（如果此仓库把外部 PR 当作 feature request，请改为 `yes`；`/triage` 会读取此标志。）_

当设置为 `yes` 时，PR 会像 issue 一样经过相同的标签和状态流程，使用对应的 `gh pr` 命令：

- **读取 PR**：`gh pr view <number>`，随后 `gh pr view <number> --comments`（在非 TTY 环境下，`--comments` 只打印评论，不打印正文），以及 `gh pr diff <number>` 查看 diff。
- **列出待 triage 的外部 PR**：`gh api --paginate 'repos/{owner}/{repo}/pulls?state=open' --jq '.[] | select(.author_association | IN("OWNER","MEMBER","COLLABORATOR") | not) | {number, title, author: .user.login, author_association, labels: [.labels[].name]}'`
- **评论 / 添加标签 / 关闭**：`gh pr comment`、`gh pr edit --add-label` / `--remove-label`、`gh pr close`。

GitHub 的 issue 与 PR 共用一套编号，因此单独出现 `#42` 时可能指两者之一：先用 `gh pr view 42` 解析，找不到时再用 `gh issue view 42`。

## 当 skill 要求“发布到 issue tracker”

创建一个 GitHub issue。

## 当 skill 要求“获取相关 ticket”

按上方**读取 issue** 的方法读取。

## Wayfinding 操作

供 `/wayfinder` 使用。**地图**是一个 issue，**子** issue 是其中的 ticket。

- **地图**：一个带 `wayfinder:map` 标签的 issue，正文包含 Notes / Decisions-so-far / Fog。`gh issue create --label wayfinder:map`。
- **子 ticket**：作为 GitHub sub-issue 关联到地图的 issue（见**将 issue 设为父 issue 的子 issue**）。如果 sub-issue 不可用，把子 issue 加到地图正文的任务列表中，并在子 issue 正文顶部写 `Part of #<map>`。标签为 `wayfinder:<type>`（`research` / `prototype` / `grilling` / `task`）。认领后，把 ticket 分配给负责的开发人员。
- **阻塞关系**：见**约定**下的**阻塞关系**。
- **前沿查询**：列出地图下未关闭的子 issue（`gh issue list --state open`，限定到该地图的 sub-issue / 任务列表），丢弃存在未关闭 blocker 的（见**统计未关闭的 blocker**，或 `Blocked by` 行中列出了未关闭的 issue）或已有 assignee 的；按地图顺序取第一个。
- **认领**：`gh issue edit <n> --add-assignee @me`，这是会话中的第一次写入。
- **解决**：`gh issue comment <n> --body "<answer>"`，然后 `gh issue close <n>`，再把上下文指针（gist 链接）追加到地图的 Decisions-so-far。
