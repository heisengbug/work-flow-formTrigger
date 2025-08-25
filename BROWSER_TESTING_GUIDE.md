# 🌐 Form Trigger 浏览器测试指南

本指南将帮助你在浏览器中完整测试Form Trigger功能，而不仅仅是运行单元测试。

## 📋 准备工作

### 1. 启动依赖服务

```bash
# 启动PostgreSQL和Temporal服务
docker compose up -d

# 验证服务状态
docker compose ps
```

确保以下服务正在运行：
- `postgres-db` (端口 5432)
- `temporal-server` (端口 7233, 8233)

### 2. 构建并启动Workflow Service

```bash
# 构建服务
make build-go

# 启动服务
./bin/workflow-service
```

你应该看到类似输出：
```
🚀 启动 Workflow Service...
🌍 Environment: 
🔌 Service Port: :5679
📦 Connected to PostgreSQL database
⏰ Connected to Temporal server
👷 Temporal Worker started
☁️  AWS SDK clients (optional for local development)
🎉 Workflow Service started successfully on :5679
📋 Form Trigger URL format: http://localhost:5679/workflow/public/webhook/workflow/{workflowId}/node/{nodeId}?webhookId={webhookId}
🔍 Press Ctrl+C to stop the service
```

## 🧪 测试步骤

### 第1步：创建测试工作流

我们提供了一个便捷的脚本来自动创建测试工作流。

#### 方法1：使用自动化脚本（推荐）

```bash
# 运行自动化脚本
./create_test_workflow.sh
```

脚本会自动：
- 创建包含Form Trigger的完整工作流
- 显示表单访问URL
- 提供测试命令

#### 方法2：手动创建（如果脚本失败）

如果自动化脚本遇到组织权限问题，你需要：

1. **首先在数据库中创建测试组织**：
```sql
-- 连接到PostgreSQL数据库
docker exec -it $(docker compose ps -q postgres-db) psql -U rds_db_admin -d postgres

-- 创建测试组织
INSERT INTO identity.organization (id, name, email_domain, website, description, allowed_auth_methods, created_by, auth_id, status)
VALUES ('test-org-123', 'Test Organization', 'test.com', 'www.test.com', 'Test org for Form Trigger', '{}', 'vQAUJlvfT', 'test-auth-123', 'ACTIVE');
```

2. **然后使用API创建工作流**：
```bash
curl -X POST http://localhost:5679/workflow/org/s6tcYb6rH/workflow \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Form Trigger Test Workflow",
    "active": true,
    "nodes": [
      {
        "id": "form-trigger-1",
        "name": "Form Trigger",
        "type": "n8n-nodes-base.formTrigger",
        "typeVersion": 2,
        "position": [260, 300],
        "parameters": {
          "path": "test-form",
          "formTitle": "测试表单",
          "formDescription": "这是一个Form Trigger测试表单",
          "responseMode": "lastNode",
          "formFields": {
            "values": [
              {
                "fieldLabel": "姓名",
                "fieldType": "text",
                "requiredField": true
              },
              {
                "fieldLabel": "邮箱",
                "fieldType": "email",
                "requiredField": true
              },
              {
                "fieldLabel": "年龄",
                "fieldType": "number",
                "requiredField": false
              },
              {
                "fieldLabel": "城市",
                "fieldType": "dropdown",
                "requiredField": false,
                "fieldOptions": {
                  "values": [
                    {
                      "option": "北京"
                    },
                    {
                      "option": "上海"
                    },
                    {
                      "option": "深圳"
                    }
                  ]
                }
              }
            ]
          }
        },
        "webhooks": [
          {
            "httpMethod": "GET",
            "path": "test-form"
          },
          {
            "httpMethod": "POST",
            "path": "test-form"
          }
        ]
      },
      {
        "id": "code-1",
        "name": "Process Data",
        "type": "n8n-nodes-base.code",
        "typeVersion": 2,
        "position": [460, 300],
        "parameters": {
          "jsCode": "// 处理表单数据\\nconst formData = $input.all()[0].json;\\nconst processedData = {\\n  message: `欢迎 ${formData.姓名}！`,\\n  email: formData.邮箱,\\n  age: formData.年龄 || '未提供',\\n  city: formData.城市 || '未选择',\\n  timestamp: new Date().toISOString()\\n};\\n\\nreturn { json: processedData };"
        }
      }
    ],
    "connections": {
      "form-trigger-1": {
        "main": [
          [
            {
              "node": "code-1",
              "type": "main",
              "index": 0
            }
          ]
        ]
      }
    }
  }'
```

### 第2步：获取工作流信息

从创建响应中获取 `workflowId`，然后查询webhook信息：

```bash
# 替换 {workflowId} 为实际的工作流ID
curl -X GET http://localhost:5679/workflow/org/s6tcYb6rH/workflow/01403496-5f8c-49ce-b82f-d20abbeb23fa
```

从响应中找到 `nodeId` 和 `webhookId`。

### 第3步：浏览器测试

#### 3.1 测试GET请求（显示表单）

在浏览器中访问：
```
http://localhost:5679/workflow/public/webhook/workflow/01403496-5f8c-49ce-b82f-d20abbeb23fa/node/form-trigger-1?webhookId=598e2bac-fa80-496d-ac63-ab66424548b3
```

你应该看到：
- ✅ 一个美观的HTML表单
- ✅ 包含标题："测试表单"
- ✅ 包含描述："这是一个Form Trigger测试表单"
- ✅ 四个字段：姓名(必填)、邮箱(必填)、年龄(可选)、城市(下拉选择)
- ✅ 必填字段有红色星号标记
- ✅ 邮箱字段使用email输入类型
- ✅ 城市字段显示为下拉选择框

#### 3.2 测试表单验证

**测试1：提交空表单**
- 点击提交按钮
- ✅ 应该显示浏览器原生的必填字段验证错误

**测试2：提交无效邮箱**
- 填写姓名："张三"
- 填写邮箱："invalid-email"
- 点击提交
- ✅ 应该显示邮箱格式错误

#### 3.3 测试成功提交

**测试3：提交有效数据**
- 填写姓名："李四"
- 填写邮箱："lisi@example.com"
- 填写年龄："25"
- 选择城市："北京"
- 点击提交
- ✅ 应该显示处理后的数据响应，类似：

```json
{
  "message": "欢迎 李四！",
  "email": "lisi@example.com",
  "age": "25",
  "city": "北京",
  "timestamp": "2024-08-24T14:30:00.000Z"
}
```

### 第4步：API测试

你也可以直接使用curl测试POST请求：

```bash
curl -X POST "http://localhost:5679/workflow/public/webhook/workflow/{workflowId}/node/{nodeId}?webhookId={webhookId}" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d "姓名=王五&邮箱=wangwu@example.com&年龄=30&城市=上海"
```

## 🔧 故障排除

### 常见问题

1. **服务无法启动**
   ```bash
   # 检查端口占用
   lsof -i :5679
   
   # 检查数据库连接
   docker compose logs postgres-db
   ```

2. **表单无法显示**
   - 确认workflowId、nodeId、webhookId正确
   - 检查工作流是否为active状态
   - 查看服务日志

3. **表单提交失败**
   - 检查Content-Type是否为`application/x-www-form-urlencoded`
   - 确认字段名称与配置完全匹配
   - 查看服务器错误日志

### 调试技巧

1. **启用详细日志**
   ```bash
   # 设置环境变量启用调试日志
   export LOG_LEVEL=debug
   ./bin/workflow-service
   ```

2. **查看数据库状态**
   ```bash
   # 连接到PostgreSQL查看数据
   docker exec -it $(docker compose ps -q postgres-db) psql -U rds_db_admin -d postgres
   
   # 查看工作流表
   SELECT * FROM workflow_entity;
   SELECT * FROM workflow_webhook_entity;
   ```

3. **监控Temporal**
   - 访问 http://localhost:8233 查看Temporal Web UI
   - 查看工作流执行状态

## 🎯 高级测试场景

### 多字段类型测试

创建包含更多字段类型的复杂表单：

```json
{
  "fieldLabel": "评分",
  "fieldType": "number",
  "requiredField": true
}
```

### 多选下拉测试

```json
{
  "fieldLabel": "兴趣爱好",
  "fieldType": "dropdown",
  "multiselect": true,
  "fieldOptions": {
    "values": [
      {"option": "编程"},
      {"option": "音乐"},
      {"option": "运动"},
      {"option": "阅读"}
    ]
  }
}
```

### 响应模式测试

- `responseMode: "onReceived"` - 异步处理，立即返回executionId
- `responseMode: "lastNode"` - 同步处理，返回最终结果
- `responseMode: "responseNode"` - 通过Respond to Webhook节点自定义响应

## 📊 性能测试

使用工具如Apache Bench进行压力测试：

```bash
# 测试表单页面加载性能
ab -n 100 -c 10 "http://localhost:5679/workflow/public/webhook/workflow/{workflowId}/node/{nodeId}?webhookId={webhookId}"

# 测试表单提交性能
ab -n 100 -c 10 -p form_data.txt -T "application/x-www-form-urlencoded" "http://localhost:5679/workflow/public/webhook/workflow/{workflowId}/node/{nodeId}?webhookId={webhookId}"
```

## 🎉 完成

恭喜！你已经成功完成了Form Trigger的完整浏览器测试。这个测试覆盖了：

- ✅ 动态HTML表单生成
- ✅ 客户端表单验证
- ✅ 服务端数据验证
- ✅ 工作流执行
- ✅ 数据处理和响应

Form Trigger节点现在可以在生产环境中使用了！
