# HomeBox 领域上下文

自托管的家庭物品管理系统：一个 Group（群组/家庭）拥有物品，并设置全局货币用于展示物品价值。金额在数据库中以纯数字存储，货币含义由所属 Group 的货币代码决定。

## Language

**货币代码（Currency code）**:
货币的规范标识符，采用 ISO 4217 标准（CNY、USD、EUR）。是 Group 设置中存储、并在 API 中传输的值；约定数据库存小写、API 返回大写。人民币的规范代码是 CNY。
_Avoid_: RMB（人民币通用缩写，不是合法 ISO 4217 代码）、currency

**货币符号（Currency symbol）**:
金额展示时由货币代码经 Intl.NumberFormat 推导出的符号（CNY → ¥、USD → $）。不存储、不传输、不参与领域逻辑。
_Avoid_: currency code、手写符号映射

**货币名称（Currency name）**:
货币选择下拉框中展示的人类可读名称（如 "Chinese Yuan"）。仅展示用，不得与存储代码混用。
_Avoid_: 货币代码、currency

**Group**:
物品与设置（含货币）的归属单元。货币是 Group 级属性；Item 不持有货币字段。
_Avoid_: 家庭、租户、账户

**Item**:
库存物品条目，含购买价（purchasePrice）、原价（originalPrice）等纯数字金额字段，其货币含义由所属 Group 的货币代码决定。
_Avoid_: 资产、货物

**附件缩略图（Attachment thumbnail）**:
为已属于 Item 的照片附件生成的展示用缩小图像，不替代原图。
_Avoid_: NAS 浏览预览、缓存图

**NAS 浏览预览（NAS browse preview）**:
NAS 文件尚未导入 Item 前，浏览候选项时展示的缩小图像。
_Avoid_: 附件缩略图、裸用“缩略图”

**预生成（Prewarm）**:
在用户首次请求前创建派生缩略图的过程；失败不阻止附件使用或后续按需生成。
_Avoid_: 首次生成、缓存

**购买日期（Purchase date）**:
Item 的购买发生日期（`purchaseTime`），只有日期、没有时间，按 UTC+8 的日历日理解；照片推导只填这个字段。
_Avoid_: 购买时间、上传时间

**拍摄日期（Date taken）**:
照片 EXIF `DateTimeOriginal` 记录的日期，按 UTC+8 日历日取用；不是上传日期或文件修改日期。
_Avoid_: 上传日期、导出日期

**照片日期（Photo date）**:
照片推导实际采用的日期：优先拍摄日期；拿不到时取可识别文件名里的时间（微信 `mmexport` 文件名里的是导出时间）。
_Avoid_: 上传日期

**照片（Photo）**:
类型为 photo 的附件；详情页的 Photos 区只展示照片。
_Avoid_: 把说明书、保修、收据等其它附件也叫照片

**复制（Duplicate）**:
以源 Item 的信息新建一个独立副本的动作，源 Item 本身保持不变。
_Avoid_: 拷贝、克隆

**源 Item（Source item）**:
被用来复制出副本的原 Item。
_Avoid_: 原物品、模板

**副本（Copy）**:
由复制产生、与源 Item 相互独立的 Item。
_Avoid_: 拷贝、克隆

**照片推导（Photo date derivation）**:
编辑页插入照片时，若 Item 的购买日期为空或为当天，就尝试用这张照片的照片日期改写购买日期的过程。取不到日期时保持原值，后插入的照片可再次尝试。
_Avoid_: 自动填日期
