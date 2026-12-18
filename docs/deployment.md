# 线上部署与验证

> 最后核对：2026-12-18 · 线上 `v0.1.26`（commit `9f49b56`）。
>
> 本文记录 HomeBox 线上实例的位置，以及版本发布后的上线、验证、备份和回滚流程。NAS / Portainer 的账号、密码与 API token 不写入仓库，使用维护者自己的会话或凭据管理器中的既有登录。

## 当前线上实例

| 项目 | 位置 / 值 |
| --- | --- |
| 线上入口 | <http://192.168.101.200:3100> |
| 主机 | `COOLGUY-NAS`（QNAP，内网 IP `192.168.101.200`） |
| 容器 / Compose 服务 | 容器 `homebox-my`，Compose 服务名 `homebox` |
| 当前镜像 | `hellocoolguy/homebox:v0.1.26`（固定到 release tag，不使用 `latest`） |
| 端口 | NAS `3100` → 容器 `7745` |
| 数据目录（Windows SMB） | `\\192.168.101.200\Public\App\homebox` |
| 容器内数据目录 | `/data/`（宿主机 `/share/Public/App/homebox`） |
| NAS 照片导入目录 | `/share/CoolGuy/Pictures/NPhotos/Photos From 2025.11(Mi 15)` → `/MI15` |
| 备份目录 | `\\192.168.101.200\Public\App\homebox-backups\` |
| Portainer | <http://192.168.101.200:9000> → 环境 `local` → Stacks → `homebox-my` |

2026-12-18 记录时 Portainer 内部 ID 为 stack `46`、environment（endpoint）`2`。重建 stack 后 ID 可能变化，操作时以名字 `homebox-my` / `local` 为准。

## 发布之后如何上线

GitHub Actions 推送 release 镜像**不会自动更新线上实例**。当前线上由 NAS 上的 Portainer 管理，发布完成后还需要手动更新 stack。

### 1. 等待整个发布工作流成功

按 [README](../README.md) 的「Docker 镜像发布」打 tag 并推送，然后用 `gh run view <run-id> --repo coolguy001tv/homebox` 确认整个 run 为 `success`，所有 job 都通过。

> **注意**：`Publish Release` 的 `Publish Homebox` job 与后端 / 前端测试 job 并行；测试或 lint 失败时，镜像仍可能已经推到 Docker Hub。不要只看 publish job 的绿色，也不要把失败 run 的镜像上线。

首轮 `v0.1.26` 就曾因 `golangci-lint` 失败后修复重发；最终记录的 tag / 镜像 / 线上提交均为 `9f49b56`。

### 2. 确认 Docker Hub 上的 release 镜像

`hellocoolguy/homebox:vX.Y.Z` 与 `latest` 的 digest 应一致，并且包含 `amd64`、`arm64`、`arm/v7` 三个架构。可以用下面的地址查看 digest、更新时间和 `images`：

```text
https://hub.docker.com/v2/repositories/hellocoolguy/homebox/tags/vX.Y.Z/
```

### 3. 停服并备份数据库

1. 在 Portainer 停止 stack `homebox-my`，确认 `http://192.168.101.200:3100/api/v1/status` 已无法连接。
2. 把数据目录中的 `homebox.db`、`homebox.db-wal`、`homebox.db-shm` **三个一起**复制到 `\\192.168.101.200\Public\App\homebox-backups\<YYYY-MM-DD>-pre-<版本>\`。WAL 中可能还有尚未合并的数据，不能只复制主文件。同时保存当前 stack 的 Compose YAML（本次保存为 `stack-original.yml`）。
3. 对备份副本运行 SQLite `PRAGMA integrity_check`，结果应为 `ok`；记录 `items` 总数，升级后用来对比。

### 4. 更新 stack 镜像

**推荐（Portainer 界面）**：打开 `homebox-my` → Edit，只把 Compose 中的 `image:` 改成新的 release tag，保持其他配置不变；启用重新拉取镜像并重新部署，提交后等待部署结束。

**可选（Portainer API）**：需要在已登录的 Portainer 同源浏览器标签里调用（仓库不保存登录凭据或 token）。2026-12-18 实际使用的流程：

- `GET /api/stacks/46/file` 返回 `StackFileContent`；成功响应的 `X-CSRF-Token` 响应头是后续写请求需要的 CSRF token。
- `PUT /api/stacks/46?endpointId=2`，带 `X-CSRF-Token` 和 `Content-Type: application/json`，请求体字段：

  ```json
  {
    "StackFileContent": "<完整的新 Compose YAML>",
    "Env": [],
    "RepullImageAndRedeploy": true
  }
  ```

- 返回 `200` 且栈的 `Status` 为 `1` 后，等待容器启动。

### 5. 上线验证

```powershell
# 版本应等于新 release tag，commit 应等于该 tag 指向的提交
(Invoke-RestMethod 'http://192.168.101.200:3100/api/v1/status').build

# 物品总数应与升级前备份一致
(Invoke-RestMethod 'http://192.168.101.200:3100/api/v1/items?page=1&pageSize=1').total
```

- 在浏览器打开任意一个物品详情页；`v0.1.26` 及以上应能看到「复制」按钮。**不要点击**，除非确实要创建副本。
- `v0.1.26` 新增的路由可以做无写入探测：对不存在的全零 UUID 发 `POST`，应返回 `404 application/json` 和 `{"error":"Not Found"}`。

  ```powershell
  Invoke-WebRequest -Method Post `
    -Uri 'http://192.168.101.200:3100/api/v1/items/00000000-0000-0000-0000-000000000000/duplicate' `
    -SkipHttpErrorCheck
  ```

  不要用真实物品 ID 做这个探测，否则会真的创建副本。
- 在 Portainer 确认 `homebox-my` 容器为 `running`，镜像为本次的 release tag。

> 当前线上实例使用 `HBOX_OPTIONS_NO_AUTH=true`，因此上面的验证请求不需要 Authorization；如果以后启用登录，需要先补上认证信息。

### 6. 回滚

- **只回滚代码**：在 Portainer 把 stack 的 `image:` 改回上一个 release tag，重新部署即可。
- **需要恢复数据时**：先停止 stack，再把备份的 `homebox.db`、`homebox.db-wal`、`homebox.db-shm` 三个文件复制回数据目录，然后启动。恢复会丢失备份之后产生的写入，只在确实需要时使用。

## 2026-12-18 部署记录

- 发布：`v0.1.26` 指向 `9f49b56`；[Publish Release #50204162404](https://github.com/coolguy001tv/homebox/actions/runs/50204162404) 全部 job 成功；Docker Hub `v0.1.26` / `latest` 为三平台镜像（digest `sha256:b3428683eba714e4d019ad8c93f011e07198110f135cc643165d404ddfbd60c6`）。
- 备份：`\\192.168.101.200\Public\App\homebox-backups\2026-12-18-pre-v0.1.26`，含升级前的数据库三个文件和原 stack 配置 `stack-original.yml`（此前镜像为 `v0.1.24`）；备份的 `PRAGMA integrity_check` 为 `ok`，`items` 为 443。
- 线上验证：状态接口返回 `build.version=v0.1.26`、`build.commit=9f49b56`；容器 `homebox-my` 运行 `hellocoolguy/homebox:v0.1.26`；升级前后 `items` 总数均为 443；物品详情页显示「复制」按钮。
