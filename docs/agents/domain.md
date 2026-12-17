# 领域文档

说明工程 skill 在探索代码库时应如何使用本仓库的领域文档。

## 探索前先阅读

- 根目录的 **`GLOSSARY.md`**，或
- 如果根目录存在 **`GLOSSARY-MAP.md`**：它指向每个上下文的 `GLOSSARY.md`。阅读与主题相关的那些。
- **`docs/adr/`**：阅读涉及即将工作领域的 ADR。在多上下文仓库中，还要检查 `src/<context>/docs/adr/` 中上下文范围内的决策。

如果这些文件不存在，**静默继续**。不要指出它们的缺失，也不要主动建议创建它们。`/domain-modeling` skill（通过 `/grill-with-docs` 和 `/improve-codebase-architecture` 到达）会在术语或决策真正确定时按需创建它们。

## 文件结构

单上下文仓库（大多数仓库）：

```
/
├── GLOSSARY.md
├── docs/adr/
│   ├── 0001-event-sourced-orders.md
│   └── 0002-postgres-for-write-model.md
└── src/
```

多上下文仓库（根目录存在 `GLOSSARY-MAP.md`）：

```
/
├── GLOSSARY-MAP.md
├── docs/adr/                          ← 系统级决策
└── src/
    ├── ordering/
    │   ├── GLOSSARY.md
    │   └── docs/adr/                  ← 上下文特定的决策
    └── billing/
        ├── GLOSSARY.md
        └── docs/adr/                  ← 上下文特定的决策
```

## 使用 glossary 的词汇

当输出涉及某个领域概念（在 issue 标题、重构提案、假设、测试名称中）时，使用 `GLOSSARY.md` 中定义的术语。不要偏离到 glossary 明确要求避免的同义词。

如果需要使用的概念尚未出现在 glossary 中，这是一个信号：你要么在发明项目不使用的语言（重新考虑），要么存在真正的缺口（记录给 `/domain-modeling`）。

## 标记 ADR 冲突

如果输出与现有 ADR 矛盾，明确指出来，而不是默默覆盖：

> _与 ADR-0007（event-sourced orders）矛盾，但值得重新开启，因为……_
