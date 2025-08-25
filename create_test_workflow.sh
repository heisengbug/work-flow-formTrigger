#!/bin/bash

# Form Trigger 测试工作流创建脚本
# 使用方法: ./create_test_workflow.sh

set -e

BASE_URL="http://localhost:5679"
ORG_ID="test-org-123"

echo "🚀 创建 Form Trigger 测试工作流..."

# 创建工作流
RESPONSE=$(curl -s -X POST "${BASE_URL}/workflow/org/${ORG_ID}/workflow" \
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
  }')

# 检查是否成功
if echo "$RESPONSE" | grep -q '"data"'; then
    echo "✅ 工作流创建成功！"
    
    # 提取工作流ID
    WORKFLOW_ID=$(echo "$RESPONSE" | grep -o '"id":"[^"]*"' | head -1 | cut -d'"' -f4)
    echo "📝 工作流ID: $WORKFLOW_ID"
    
    # 提取节点ID
    NODE_ID="form-trigger-1"
    echo "📝 节点ID: $NODE_ID"
    
    # 获取工作流详情以获取webhookId
    echo "🔍 获取Webhook信息..."
    WORKFLOW_DETAILS=$(curl -s "${BASE_URL}/workflow/org/${ORG_ID}/workflow/${WORKFLOW_ID}")
    
    # 提取webhookId (简化版本，实际可能需要更复杂的JSON解析)
    WEBHOOK_ID=$(echo "$WORKFLOW_DETAILS" | grep -o '"webhookId":"[^"]*"' | head -1 | cut -d'"' -f4)
    echo "📝 Webhook ID: $WEBHOOK_ID"
    
    # 生成测试URL
    FORM_URL="${BASE_URL}/workflow/public/webhook/workflow/${WORKFLOW_ID}/node/${NODE_ID}?webhookId=${WEBHOOK_ID}"
    
    echo ""
    echo "🎉 设置完成！"
    echo "📋 表单URL: $FORM_URL"
    echo ""
    echo "🌐 在浏览器中打开以下URL进行测试:"
    echo "$FORM_URL"
    echo ""
    echo "📝 或使用curl测试POST请求:"
    echo "curl -X POST '$FORM_URL' \\"
    echo "  -H 'Content-Type: application/x-www-form-urlencoded' \\"
    echo "  -d '姓名=张三&邮箱=zhangsan@example.com&年龄=25&城市=北京'"
    echo ""
    
else
    echo "❌ 工作流创建失败"
    echo "响应: $RESPONSE"
    exit 1
fi
