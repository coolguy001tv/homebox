# Image Thumbnails

Homebox 内置了图片自动缩略图功能，可以显著减少图片附件的传输流量。本页介绍该功能的使用方法和注意事项。

## 概述

默认情况下，Homebox 通过 `/api/v1/items/{id}/attachments/{attachment_id}` 直接返回用户上传的原始图片文件。对于手机拍摄的高分辨率照片（通常 4000×3000 像素、4-8MB），在列表卡片等小尺寸展示场景中会产生大量不必要的带宽消耗。

缩略图功能通过以下方式解决这个问题：

- **常用尺寸预生成**：新照片附件创建后，在后台生成 `100 / 400 / 1500` 三种常用宽度
- **按需回退**：预生成失败、队列已满、存量附件或其它宽度首次请求时，仍可按需生成
- **磁盘缓存**：后续相同尺寸的请求直接返回缓存文件，零 CPU 开销
- **原图保留**：原始文件不受影响，下载和原图接口仍使用原始文件

## API 路由

### 缩略图接口

```
GET /api/v1/items/{id}/attachments/{attachment_id}/thumb?w={width}
```

| 参数 | 类型 | 必需 | 说明 |
|------|------|------|------|
| `id` | path | 是 | 物品 UUID |
| `attachment_id` | path | 是 | 附件 UUID |
| `w` | query | 否 | 目标宽度（像素）。省略时返回原图。 |

### 鉴权

缩略图接口使用与原附件接口相同的鉴权中间件（`assetMW`），支持：

- **Bearer Token**：标准 `Authorization: Bearer <token>` 请求头
- **access_token**：URL 查询参数 `?access_token=<token>`，适用于 `<img>` 标签直接渲染

### 行为说明

| 场景 | 行为 |
|------|------|
| `?w=400` | 缩放至宽度 400px，高度等比缩放，输出 JPEG (quality 85) |
| `?w=0` 或不传 `w` | 返回原始文件 |
| 新照片附件 | 后台预生成 `100 / 400 / 1500` 三种宽度 |
| 其它宽度首次请求 | 按需生成并缓存 |
| 预生成失败或队列已满 | 不影响附件创建，后续请求按需生成 |
| 原图宽度 ≤ 目标宽度 | 不缩放，仅重新编码为 JPEG |
| 缓存文件已存在 | 直接返回缓存，跳过编解码 |
| 非图片附件 | 返回原始文件（不处理） |

### 示例

```bash
# 获取 400px 宽度的缩略图
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:7745/api/v1/items/872f387e/attachments/751e69f1/thumb?w=400"

# 配合 access_token 在 img 标签中使用
<img src="/api/v1/items/{itemId}/attachments/{attachmentId}/thumb?w=400&access_token={token}" />
```

## 缓存机制

### 缓存位置

缩略图缓存文件与原图存放在同一目录下，文件名格式为：

```
<原文件名>.thumb_w<宽度>.jpg
```

例如：

```
# 原图
./.data/<gid>/documents/a1b2c3d4.jpg

# 400px 缩略图缓存
./.data/<gid>/documents/a1b2c3d4.thumb_w400.jpg

# 1500px 缩略图缓存
./.data/<gid>/documents/a1b2c3d4.thumb_w1500.jpg
```

### 缓存管理

- 删除附件时，会同步删除原文件以及该附件所有宽度的 `*.thumb_w*.jpg` 缓存。
- 升级前的存量孤儿缓存不会自动扫描清理；如有需要可手动删除。
- 缩略图使用临时文件写入，完整写完后才发布为正式缓存，避免请求读到半成品。
- 缓存文件的总大小远小于原图，通常无需关注。
- 后台预生成队列位于进程内，最多等待 32 张源图；队列已满时放弃预生成并回退到按需生成。

### 生成失败

如果缩略图生成失败（例如源文件损坏），服务会记录错误日志并**回退到返回原图**，不会中断请求。

### NAS 导入图片

NAS 文件浏览预览使用单独的 `/api/v1/import/thumb` 接口，优先读取 NAS 的 `.@__thumb`。这部分预览不参与附件缩略图。

从 NAS 导入图片时，Homebox 会创建指向 NAS 原文件的 symlink，不复制原图。附件创建完成后，后台任务通过该 symlink 一次解码源图，依次生成 `100 / 400 / 1500` 三种本地缩略图。后续请求直接读取 Homebox 数据目录中的缓存，不再读取 NAS 原图。

## 前端集成

前端已在以下场景使用缩略图：

| 页面 | 缩略图宽度 | 说明 |
|------|------------|------|
| 物品列表卡片 (`Card.vue`) | 400px | 卡片首图；首页使用 100px |
| 表格视图 (`Table.vue`) | 400px | 表格首图列；首页使用 100px |
| 物品详情页 (`index.vue`) | 400px | 图片列表区域，`max-h-[200px]` 内展示 |
| 编辑页 (`edit.vue`) | 100px | 附件列表缩略图，高度 48px |
| 详情页弹窗 | 1500px | 点击图片放大查看时使用高质量缩略图 |

### 开发者用法

在代码中使用 `BaseAPI.thumbURL()` 生成缩略图 URL：

```typescript
const api = useUserApi();

// 获取 400px 宽度的缩略图 URL（自动附加 access_token）
const thumbUrl = api.thumbURL(itemId, attachmentId, 400);

// 获取原始图片 URL（下载等场景）
const originalUrl = api.authURL(`/items/${itemId}/attachments/${attachmentId}`);
```

## 支持的图片格式

以下格式支持缩略图生成：

- JPEG (`.jpg`, `.jpeg`)
- PNG (`.png`)
- WebP (`.webp`)
- GIF (`.gif`，仅第一帧)
- BMP (`.bmp`)
- TIFF (`.tiff`)
- HEIC / HEIF (`.heic`, `.heif`)

所有格式的缩略图统一输出为 **JPEG** 格式，质量 **85%**。GIF 动画仅保留第一帧。

## 技术参数

| 参数 | 值 |
|------|-----|
| 输出格式 | JPEG |
| 输出质量 | 85（1-100） |
| 缩放算法 | Lanczos |
| 自动旋转 | 是（读取 EXIF Orientation） |
| 预生成宽度 | 100、400、1500 |
| 预生成队列容量 | 32 张源图 |
| 并发策略 | 单 worker，一张源图解码一次 |
| 依赖库 | `github.com/disintegration/imaging` |

## 流量对比示例

以一张 4000×3000 像素、4.5MB 的典型手机照片为例：

| 展示场景 | 无缩略图 | 有缩略图 | 节省 |
|----------|----------|----------|------|
| 列表卡片 (400px) | 4.5 MB | ~30 KB | 99.3% |
| 详情页 (400px) | 4.5 MB | ~30 KB | 99.3% |
| 弹窗 (1500px) | 4.5 MB | ~500 KB | 88.9% |
| 编辑页预览 (100px) | 4.5 MB | ~5 KB | 99.9% |

## 注意事项

1. **首次请求延迟**：新照片的常用尺寸会在后台预生成；存量附件、非固定宽度或预生成未完成时，首次请求仍需要解码、缩放和编码。
2. **磁盘空间**：每个缩略图缓存文件通常为 10-100KB，对于百张图片的规模影响可忽略。如空间敏感，可定期清理 `*.thumb_w*.jpg` 文件。
3. **升级兼容**：缩略图路由为新增接口，不影响已有的原图路由和 API。现有前端代码无缝升级。
4. **GIF 动画**：缩略图仅保留 GIF 的第一帧，如需查看动画请使用原图路由。
5. **透明通道**：PNG/WebP 的透明背景在缩略图中会变为白色（JPEG 不支持透明）。
6. **进程重启**：未完成的后台任务不会持久化，请求路径仍会按需生成。

## 配置

缩略图功能暂无可配置项，使用以下硬编码值：

- JPEG 质量：`85`
- 缩放算法：`Lanczos`
- 附件缩略图预生成宽度：`100 / 400 / 1500`
- 后台队列容量：`32`

如需调整，可修改 `backend/internal/core/services/service_items_thumbnails.go` 中的 `ThumbnailQuality`、`thumbnailQueueSize` 和 `attachmentThumbnailWidths`。
