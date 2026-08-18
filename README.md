# 报销系统 (Reimbursement System)

纯 Go 标准库实现的企业报销管理后端，零第三方依赖。

## 金额单位说明

所有金额字段统一使用 **int64「分」**（1 元 = 100 分），避免浮点数精度问题。例如：
- `5000` 表示 50.00 元
- `100000` 表示 1000.00 元

## 运行方式

```bash
# 编译
go build ./cmd/server

# 运行（默认监听 :8080）
go run ./cmd/server

# 或指定端口
PORT=9090 go run ./cmd/server
```

## 项目结构

```
origin/
├── cmd/server/main.go
├── internal/
│   ├── app/app.go
│   ├── config/config.go
│   ├── model/          # 实体定义 + 校验 + 状态机
│   ├── store/          # 内存存储实现
│   ├── service/        # 业务逻辑
│   └── handler/        # HTTP 处理器
└── pkg/
    ├── httpx/          # HTTP 工具
    ├── idgen/          # ID 生成
    └── logger/         # 日志
```

## API 列表

### 员工 (Employee)

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/employees | 创建员工 |
| GET | /api/employees | 员工列表（支持 dept/role/keyword 筛选 + 分页） |
| GET | /api/employees/{id} | 获取员工详情 |
| PUT | /api/employees/{id} | 更新员工 |
| DELETE | /api/employees/{id} | 删除员工 |

### 费用类型 (Expense Type)

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/expense-types | 创建费用类型 |
| GET | /api/expense-types | 费用类型列表（支持 keyword 筛选 + 分页） |
| GET | /api/expense-types/{id} | 获取费用类型详情 |
| PUT | /api/expense-types/{id} | 更新费用类型 |
| DELETE | /api/expense-types/{id} | 删除费用类型 |

### 报销单 (Expense)

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/expenses | 创建报销单（草稿） |
| GET | /api/expenses | 报销单列表（支持 status/employee_id/type_id/keyword 筛选 + 分页） |
| GET | /api/expenses/{id} | 获取报销单详情 |
| PUT | /api/expenses/{id} | 更新报销单（仅草稿可编辑） |
| DELETE | /api/expenses/{id} | 删除报销单（仅草稿可删除） |
| POST | /api/expenses/{id}/submit | 提交报销单（draft -> submitted） |
| POST | /api/expenses/{id}/approve | 审批通过（submitted -> approved） |
| POST | /api/expenses/{id}/reject | 审批驳回（submitted -> rejected） |
| POST | /api/expenses/{id}/pay | 打款（approved -> paid） |
| POST | /api/expenses/batch-submit | 批量提交 |
| POST | /api/expenses/batch-delete | 批量删除（仅草稿） |

### 票据 (Receipt)

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/receipts | 创建票据（校验：票据金额之和 ≤ 报销单金额，最多 N 张） |
| GET | /api/receipts | 票据列表（支持 expense_id 筛选 + 分页） |
| GET | /api/receipts/{id} | 获取票据详情 |
| PUT | /api/receipts/{id} | 更新票据 |
| DELETE | /api/receipts/{id} | 删除票据 |

### 审批记录 (Approval)

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/approvals | 审批记录列表（支持 expense_id 筛选 + 分页） |
| GET | /api/approvals/{id} | 获取审批记录详情 |

### 统计 (Stats)

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/stats | 全局统计（按状态/费用类型/月度聚合） |
| GET | /api/stats/employees/{id} | 员工个人报销统计 |
| GET | /api/stats/monthly?year=YYYY | 按年月度报表 |
| GET | /api/expenses/{id}/timeline | 报销单审批时间线 |

## 状态机

报销单状态流转规则：

```
draft -> submitted -> approved -> paid
              -> rejected -> draft
```

- `draft` 只能流转到 `submitted`
- `submitted` 只能流转到 `approved` 或 `rejected`
- `approved` 只能流转到 `paid`
- `rejected` 可以回到 `draft` 重新提交
- `paid` 为终态，不可再流转

## 响应格式

统一响应结构：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

错误码映射：
- 400：参数校验错误（ValidationError）
- 404：记录不存在（ErrNotFound）
- 409：记录冲突（ErrConflict）
- 500：服务器内部错误
