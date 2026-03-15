# Mermaid 测试文件

这是一个测试 Mermaid 图表的 Markdown 文件。

## 流程图

```mermaid
graph TD
    A[开始] --> B{判断条件}
    B -->|是| C[执行操作1]
    B -->|否| D[执行操作2]
    C --> E[结束]
    D --> E
```

## 序列图

```mermaid
sequenceDiagram
    participant 用户
    participant 系统
    participant 数据库
    
    用户->>系统: 发送请求
    系统->>数据库: 查询数据
    数据库-->>系统: 返回结果
    系统-->>用户: 响应结果
```

## 甘特图

```mermaid
gantt
    title 项目进度
    dateFormat  YYYY-MM-DD
    section 阶段1
    任务A: 2024-01-01, 7d
    任务B: 7d
    section 阶段2
    任务C: 5d
    任务D: 5d
```

## 饼图

```mermaid
pie
    title 项目占比
    "前端" : 45
    "后端" : 30
    "测试" : 15
    "运维" : 10
```

## 状态图

```mermaid
stateDiagram-v2
    [*] --> 待处理
    待处理 --> 处理中: 开始处理
    处理中 --> 已完成: 处理完成
    已完成 --> [*]
    处理中 --> 待处理: 重新打开
```

---

以上是不同类型的 Mermaid 图表测试。
