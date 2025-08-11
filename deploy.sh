#!/bin/bash

echo "🚀 开始部署 AI 聊天应用..."

# 检查 Docker 是否安装
if ! command -v docker &> /dev/null; then
    echo "❌ Docker 未安装，请先安装 Docker"
    exit 1
fi

# 检查 Docker Compose 是否安装
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose 未安装，请先安装 Docker Compose"
    exit 1
fi

# 检查环境变量文件
if [ ! -f .env ]; then
    echo "❌ .env 文件不存在，请先创建并配置 .env 文件"
    exit 1
fi

# 停止现有容器
echo "🛑 停止现有容器..."
docker-compose down

# 构建并启动容器
echo "🔨 构建并启动容器..."
docker-compose up -d --build

# 检查容器状态
echo "📊 检查容器状态..."
docker-compose ps

echo "✅ 部署完成！"
echo "🌐 访问地址: http://localhost:18888"
echo "📝 查看日志: docker-compose logs -f"
