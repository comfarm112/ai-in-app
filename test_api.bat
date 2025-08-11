@echo off
echo ===== DeepSeek API 测试 =====
echo.

echo 1. 测试普通聊天 API...
curl -X POST http://localhost:18888/api/v1/chat ^
  -H "Content-Type: application/json" ^
  -d "{\"message\": \"你好，请介绍一下你自己\", \"model\": \"deepseek-chat\", \"temperature\": 0.7, \"max_tokens\": 1000, \"history\": []}"

echo.
echo.
echo 2. 测试流式聊天 API...
curl -X POST http://localhost:18888/api/v1/chat/stream ^
  -H "Content-Type: application/json" ^
  -d "{\"message\": \"写一个简单的 Go 程序\", \"model\": \"deepseek-chat\", \"temperature\": 0.7, \"max_tokens\": 1000, \"history\": []}"

echo.
echo ===== 测试完成 =====
pause
