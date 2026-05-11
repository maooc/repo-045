# 企业数据报表订阅与定时推送系统 (MVP)

全国连锁餐饮集团数据报表订阅系统的 MVP 版本，实现报表订阅、定时/手动生成、Mock 邮件推送、推送记录查看的完整闭环。

## 技术栈

- Go 1.22
- Echo v4 (Web 框架)
- GORM (ORM)
- PostgreSQL 15
- JWT (认证)
- robfig/cron/v3 (定时调度)

## 核心特性

### 1. RBAC 权限控制
- **admin**: 系统管理员，拥有所有权限，可查看审计日志
- **analyst**: 数据分析师，可创建/管理订阅、手动执行任务
- **manager**: 区域经理，只能查看自己的推送记录

### 2. 任务幂等性
通过 `subscription_id + report_date` 唯一索引，确保同一天不会重复生成同一订阅的任务。

### 3. 动态定时调度
- 启动时自动加载所有活跃订阅
- **新建订阅后立即进入调度**
- **暂停订阅时从调度移除**
- **恢复订阅时重新加入调度**

### 4. Mock 服务
- **Mock 邮件服务**: 邮件发送直接写入 `push_logs` 表
- **Mock 报表服务**: 使用内置 seed 销售汇总数据，不依赖真实数据源

## 快速启动

### Docker 单文件启动

```bash
# 构建镜像
docker build -t enterprise-system .

# 运行容器（使用端口 18045）
docker run -d -p 18045:8080 --name enterprise-system enterprise-system

# 查看日志
docker logs -f enterprise-system
```

服务启动后访问: http://localhost:18045/health

## 测试账号

| 用户名 | 密码 | 角色 | 说明 |
|--------|------|------|------|
| admin | admin123 | admin | 系统管理员 |
| analyst1 | analyst123 | analyst | 数据分析师1 |
| analyst2 | analyst123 | analyst | 数据分析师2 |
| manager_north | manager123 | manager | 华北区经理 |
| manager_east | manager123 | manager | 华东区经理 |
| manager_south | manager123 | manager | 华南区经理 |

## API 接口 (共 10 个)

### 1. 登录
```bash
curl -X POST http://localhost:18045/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username":"analyst1","password":"analyst123"}'
```

**响应**:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIs...",
  "user": {
    "id": "uuid",
    "username": "analyst1",
    "email": "analyst1@restaurant.com",
    "role": "analyst",
    "region": "数据部"
  }
}
```

### 2. 报表模板列表
```bash
curl http://localhost:18045/api/v1/templates \
  -H "Authorization: Bearer <token>"
```

### 3. 创建订阅 (需要 analyst 或 admin 角色)
```bash
# 先获取 manager_north 的 ID
curl http://localhost:18045/api/v1/templates \
  -H "Authorization: Bearer <analyst_token>"

# 创建订阅（创建后自动加入定时调度）
curl -X POST http://localhost:18045/api/v1/subscriptions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <analyst_token>" \
  -d '{
    "template_id": "<template_uuid>",
    "manager_id": "<manager_uuid>",
    "name": "华北区销售日报",
    "cron_expression": "0 8 * * *",
    "report_type": "daily_sales",
    "email_subject": "【华北区】销售日报",
    "parameters": "{\"region\":\"华北区\"}"
  }'
```

### 4. 订阅列表
```bash
curl http://localhost:18045/api/v1/subscriptions \
  -H "Authorization: Bearer <token>"
```
- analyst: 只看到自己创建的订阅
- manager: 只看到推送给自己的订阅
- admin: 看到所有订阅

### 5. 暂停/恢复订阅 (需要 analyst 或 admin 角色)
```bash
# 暂停（从调度器移除）
curl -X PUT http://localhost:18045/api/v1/subscriptions/<subscription_id>/status \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <analyst_token>" \
  -d '{"action":"pause"}'

# 恢复（重新加入调度器）
curl -X PUT http://localhost:18045/api/v1/subscriptions/<subscription_id>/status \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <analyst_token>" \
  -d '{"action":"resume"}'
```

### 6. 手动执行订阅 (需要 analyst 或 admin 角色)
```bash
curl -X POST http://localhost:18045/api/v1/subscriptions/<subscription_id>/execute \
  -H "Authorization: Bearer <analyst_token>"
```
**幂等验证**: 同一天重复调用会返回 409 Conflict。

### 7. 任务列表
```bash
curl http://localhost:18045/api/v1/jobs \
  -H "Authorization: Bearer <token>"
```

### 8. 推送记录列表
```bash
curl http://localhost:18045/api/v1/push-logs \
  -H "Authorization: Bearer <token>"
```
- manager: 只看到自己的推送记录
- admin/analyst: 看到所有推送记录

### 9. 下载模拟报表内容
```bash
curl http://localhost:18045/api/v1/reports/<job_id>/download \
  -H "Authorization: Bearer <token>" \
  -o report.json
```

### 10. 审计日志列表 (需要 admin 角色)
```bash
curl http://localhost:18045/api/v1/admin/audit-logs \
  -H "Authorization: Bearer <admin_token>"
```

## 验收步骤

### 步骤 1: analyst 登录创建日报订阅
```bash
# 1. analyst1 登录
ANALYST_TOKEN=$(curl -s -X POST http://localhost:18045/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username":"analyst1","password":"analyst123"}' | python3 -c "import sys,json; print(json.load(sys.stdin)['token'])")

echo "Analyst Token: ${ANALYST_TOKEN:0:50}..."

# 2. 获取模板列表
curl http://localhost:18045/api/v1/templates \
  -H "Authorization: Bearer $ANALYST_TOKEN"

# 3. 查看现有订阅列表（seed 数据）
curl http://localhost:18045/api/v1/subscriptions \
  -H "Authorization: Bearer $ANALYST_TOKEN"
```

### 步骤 2: 调用手动执行接口生成任务
```bash
# 获取第一个订阅 ID
SUBSCRIPTION_ID=$(curl -s http://localhost:18045/api/v1/subscriptions \
  -H "Authorization: Bearer $ANALYST_TOKEN" | python3 -c "import sys,json; print(json.load(sys.stdin)[0]['id'])")

echo "Subscription ID: $SUBSCRIPTION_ID"

# 执行订阅
curl -s -X POST "http://localhost:18045/api/v1/subscriptions/$SUBSCRIPTION_ID/execute" \
  -H "Authorization: Bearer $ANALYST_TOKEN" | python3 -m json.tool

# 查看任务列表
curl http://localhost:18045/api/v1/jobs \
  -H "Authorization: Bearer $ANALYST_TOKEN" | python3 -m json.tool
```

### 步骤 3: 重复调用同一天任务，验证不会重复推送
```bash
# 再次执行同一个订阅（预期返回 409 Conflict）
curl -s -X POST "http://localhost:18045/api/v1/subscriptions/$SUBSCRIPTION_ID/execute" \
  -H "Authorization: Bearer $ANALYST_TOKEN" | python3 -m json.tool

# 预期返回:
# {
#   "error": "job already exists for today",
#   "job_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
# }
```

### 步骤 4: manager 查询自己的推送记录
```bash
# manager_north 登录
MANAGER_TOKEN=$(curl -s -X POST http://localhost:18045/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username":"manager_north","password":"manager123"}' | python3 -c "import sys,json; print(json.load(sys.stdin)['token'])")

# 查看自己的推送记录
curl http://localhost:18045/api/v1/push-logs \
  -H "Authorization: Bearer $MANAGER_TOKEN" | python3 -m json.tool
```

### 步骤 5: admin 查看审计日志
```bash
# admin 登录
ADMIN_TOKEN=$(curl -s -X POST http://localhost:18045/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}' | python3 -c "import sys,json; print(json.load(sys.stdin)['token'])")

# 查看审计日志
curl http://localhost:18045/api/v1/admin/audit-logs \
  -H "Authorization: Bearer $ADMIN_TOKEN" | python3 -m json.tool
```

## 项目结构

```
.
├── config/           # 数据库配置
├── handlers/         # API 处理器
│   ├── auth.go       # 登录接口
│   ├── template.go   # 报表模板接口
│   ├── subscription.go # 订阅相关接口（含动态调度）
│   ├── job.go        # 任务列表接口
│   ├── push_log.go   # 推送记录接口
│   ├── report.go     # 报表下载接口
│   └── audit_log.go  # 审计日志接口
├── middleware/       # 中间件
│   └── auth.go       # JWT 认证 + RBAC
├── models/           # 数据模型
│   └── models.go     # 6 张表定义
├── scheduler/        # 定时调度器
│   └── scheduler.go  # cron 调度管理（动态添加/移除）
├── services/         # Mock 服务
│   ├── mock_email.go # Mock 邮件服务
│   └── mock_report.go # Mock 报表生成
├── seed/             # Seed 数据
│   └── seed.go       # 用户/模板/订阅初始化
├── utils/            # 工具函数
│   ├── jwt.go        # JWT 生成/解析
│   └── audit.go      # 审计日志工具
├── Dockerfile
├── go.mod
├── go.sum
├── main.go
└── startup.sh
```

## 数据表结构

| 表名 | 说明 |
|------|------|
| users | 用户表（含角色 RBAC） |
| report_templates | 报表模板表 |
| report_subscriptions | 报表订阅表 |
| report_jobs | 报表任务表（唯一索引 `(subscription_id, report_date)` 实现幂等） |
| push_logs | 推送日志表 |
| audit_logs | 审计日志表 |

## 调度日志说明

启动后查看日志可以看到调度器状态：

```
api-1  | Scheduler initialized
api-1  | 2026/05/02 04:54:12 Scheduled subscription 96c2a9d9... with cron: 0 8 * * * (entryID: 1)
api-1  | 2026/05/02 04:54:12 Scheduled subscription c5d893ef... with cron: 0 8 * * * (entryID: 2)
api-1  | 2026/05/02 04:54:12 Scheduled subscription a2c62944... with cron: 0 8 * * * (entryID: 3)
api-1  | 2026/05/02 04:54:12 Scheduler started
```

- 新建订阅时: `Scheduled subscription xxx with cron: 0 8 * * * (entryID: 4)`
- 暂停订阅时: `Unscheduled subscription xxx`
- 恢复订阅时: `Scheduled subscription xxx with cron: 0 8 * * * (entryID: 5)`
