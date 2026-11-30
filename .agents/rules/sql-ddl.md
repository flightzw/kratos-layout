# SQL DDL 规则

统一 MySQL 建表、索引定义及相关软删除 SQL 的写法。

## 首次使用初始化

首次执行 MySQL DDL 编写、修改或审查任务时，先检查下表与当前对话中的明确约定。
仅维护本规则文档时不触发初始化。

| 约定 | 已确认值 |
| --- | --- |
| 表名形式 | 未确认 |
| 软删除机制 | 未确认 |

1. 存在未确认项时，一次性向用户确认：表名使用单数（如 `user`）还是复数（如 `users`），
   是否使用软删除机制（是／否）。只询问缺失项；已有明确确认的选择直接复用。
   现有表结构和示例可作为讨论依据，不能代替用户确认。
2. 等待明确答复后，将结果写入上表：表名形式为“单数”或“复数”，软删除机制为“使用”或“不使用”。
   答复前可阅读现有结构与查询，暂缓依赖这些选择的 DDL 设计或修改。
3. 后续任务直接读取已确认值，不重复询问；用户明确变更约定时同步更新。
   约定默认用于新表；既有表保留原命名和删除语义，迁移须由具体任务明确要求。

使用软删除时，新表默认添加可空的 `deleted_at`，并按下文“软删除与唯一性”处理业务唯一索引；
不使用时不添加软删除字段。需求明确的表级例外单独说明，不擅自改变整体约定。

## 编写原则

- 根据字段语义、查询条件、排序及唯一性要求编写 SQL，使用目标 MySQL 版本支持的语法。
- 新表使用完整 `CREATE TABLE`；已有表变更使用 `ALTER TABLE`，区分初始化与增量 SQL。

## 建表规则

- 表名、字段名使用小写 `snake_case`，名称准确表达业务含义；表名单复数遵循已确认约定，标识符统一加反引号。
- 显式指定 `ENGINE = InnoDB` 和 `DEFAULT CHARSET = utf8mb4`。
  排序规则沿用目标库约定；涉及大小写、重音或唯一性比较时明确其语义。
- 每表显式声明主键。主键及关联字段的类型、有无符号属性保持一致。
- 禁止定义数据库外键约束，包括 `FOREIGN KEY`、列级 `REFERENCES` 及外键级联操作。
  表间关联通过普通字段表达，按查询需求建立索引。
- 按业务范围选择类型和长度；金额等精确数值使用 `DECIMAL(p, s)`，精度由需求确定。
  字符串长度与接口约束一致，不凭示例新增业务上限。
- 非时间类型字段必须显式声明 `NOT NULL`，禁止 `DEFAULT NULL`；`deleted_id` 同样不可为空。
  时间类型字段（如 `DATE`、`DATETIME`、`TIMESTAMP`）允许按业务需要声明 `NULL DEFAULT NULL`，
  并在备注中说明空值含义，如“尚未完成”或“尚未发生”；必填时间仍须声明 `NOT NULL`。
  主键及业务唯一键的非空约束优先，时间类型字段参与这些键时同样必须为 `NOT NULL`。
  `deleted_at` 使用 `NULL DEFAULT NULL` 表示未删除。默认值须有业务含义，不使用零时间、零值或空串代替缺失。
- 创建、更新时间字段建议命名为 `created_at`、`updated_at`；需要软删除时使用可空的 `deleted_at`。
  新表时间精度优先统一为 `DATETIME(3)`，明确由应用还是数据库维护，不擅改既有时间行为。
- 按需使用审计字段：`creator_id`（创建人 ID）、`creator`（创建人名称）、
  `updater_id`（更新人 ID）、`updater`（更新人名称）。所选字段集中声明，并严格按上述顺序排列；
  未使用的字段直接省略，不要求成组添加。
  ID 字段与对应主体标识的类型及有无符号属性保持一致，名称字段长度按业务约定确定；
  均声明 `NOT NULL`，默认值须有明确业务含义，备注使用对应的中文说明。
- 字段与表添加简短、准确的中文 `COMMENT`；带单位的数值写明单位。
  只有需求要求时才添加状态、租户、审计等字段。
- 状态、类型等枚举字段的备注统一为 `字段说明: 0-AAA，1-CCC`：使用英文冒号加一个空格、
  半角连字符及中文逗号，按枚举值升序列出全部合法取值及明确含义。
  取值与业务枚举定义保持一致，不为套用格式新增取值或调整编号；枚举变更时同步更新备注。

## 索引规则

| 类型 | 定义与命名 |
| --- | --- |
| 主键 | `PRIMARY KEY`，独立一行 |
| 唯一索引 | `UNIQUE KEY`，命名为 `uk_<table>_<meaning>`，表达业务唯一性 |
| 普通索引 | `KEY`，命名为 `idx_<table>_<meaning>`，对应实际过滤、关联或排序 |

- 联合索引按查询组合确定列序，通常先考虑等值条件，再考虑范围与排序，遵循最左前缀原则。
  不机械按字段选择性排序，不为每个字段建立单列索引。
- 检查主键、唯一索引和已有联合索引的覆盖关系，避免重复或无收益的前缀索引。
  低区分度字段的单列索引、前缀索引和宽索引按实际查询需要选择。
- 业务唯一键列必须为 `NOT NULL`，并明确排序规则对唯一性比较的影响。MySQL 唯一索引允许多个 `NULL`，
  `UNIQUE (业务列, deleted_at)` 不能保证 `deleted_at IS NULL` 的有效记录唯一。
  需要“仅未删除记录唯一”时采用下文删除 ID 方案。
- 新表索引统一写入建表语句；已有表新增索引使用 `ALTER TABLE ... ADD KEY / ADD UNIQUE KEY`。
  不默认指定 `ALGORITHM`、`LOCK` 等选项，其可用性取决于目标版本和具体操作。

## 软删除与唯一性

- 启用软删除时，以 `deleted_at` 记录删除时间，默认使用可空的 `DATETIME(3)`；
  有效记录满足 `deleted_at IS NULL`。仅有主键或普通索引的表不引入 `deleted_id`。
- 存在业务唯一索引（不含主键）且启用软删除时，引入 `deleted_id`，类型及有无符号属性与主键一致，
  声明 `NOT NULL DEFAULT 0`。有效记录取 `0`，删除后取本行主键 ID；主键必须为非零且不复用的 ID。
  使用 `deleted_id` 时，两个软删除字段必须相邻，按 `deleted_id`、`deleted_at` 的顺序声明。
- 允许删除后复用的业务键，将 `deleted_id` 追加到其唯一索引末尾，如 `UNIQUE (code, deleted_id)`；
  多个此类唯一索引共用同一删除 ID 列。删除后仍须全局唯一的业务键保留原索引，并明确说明。
- 软删除设置 `deleted_at`，同时限定记录尚未删除；仅在表存在 `deleted_id` 时，
  在同一条 `UPDATE` 中同步设置 `deleted_id = id`。批量删除按每行自身 ID 赋值，
  不能统一填入某一 ID 或用时间戳代替；业务编号保留原值。
- 恢复时将 `deleted_at` 置为 `NULL`，同时限定记录已删除；仅在表存在 `deleted_id` 时，
  在同一条 `UPDATE` 中同步将其重置为 `0`。业务键已被有效记录占用时返回唯一性冲突，不覆盖现有记录。
- `deleted_id` 仅用于唯一索引隔离，不额外引入删除标记列。

## 排版与示例

SQL 关键字和类型大写，缩进统一为 2 个空格；每个字段、约束、索引独占一行。
按“业务字段 → 审计字段（存在时）→ 创建及更新时间字段 → 软删除字段 → 主键 → 唯一索引 → 普通索引”排列；
软删除字段按 `deleted_id`（存在时）、`deleted_at` 排列。语句以分号结束，语句间空一行。
类型写作 `DATETIME(3)`，不靠大量空格对齐列；说明性注释使用 `-- `。

以下示例假设已确认使用单数表名和软删除：编号仅在有效记录中唯一，删除后可复用，列表按创建时间和 ID 排序，
示例不代表初始化结果，实际表名单复数及软删除字段按已确认约定调整。

```sql
CREATE TABLE `example_item` (
  `id` BIGINT NOT NULL AUTO_INCREMENT COMMENT '记录 ID',
  `code` VARCHAR(32) NOT NULL COMMENT '业务编号',
  `created_at` DATETIME(3) NOT NULL COMMENT '创建时间',
  `updated_at` DATETIME(3) NOT NULL COMMENT '更新时间',
  `deleted_id` BIGINT NOT NULL DEFAULT 0 COMMENT '删除标识: 0-未删除，其他值-已删除记录自身 ID',
  `deleted_at` DATETIME(3) NULL DEFAULT NULL COMMENT '删除时间',
  PRIMARY KEY (`id`),
  UNIQUE KEY `uk_example_item_code_deleted_id` (`code`, `deleted_id`),
  KEY `idx_example_item_created_at_id` (`created_at`, `id`)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4 COMMENT = '示例记录表';

-- 仅用于已有表尚无该索引的场景，与上面的完整建表语句二选一。
ALTER TABLE `example_item`
  ADD KEY `idx_example_item_created_at_id` (`created_at`, `id`);
```
