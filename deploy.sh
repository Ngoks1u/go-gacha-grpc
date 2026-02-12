#!/bin/bash

# ================= 配置区域 =================
# 服务器 IP 地址
SERVER_IP="150.158.45.223"
# 服务器用户名
SERVER_USER="root"
# 服务器上存放项目的路径 (记得先在服务器 mkdir 创建好这个目录)
REMOTE_DIR="/root/go-gacha-service"
# ===========================================

# 遇到错误立即停止
set -e

# 定义颜色输出
GREEN='\033[0;32m'
NC='\033[0m'

echo -e "${GREEN}1. 准备部署环境...${NC}"
# 确保本地没有残留的压缩包
rm -f deploy_package.tar.gz

# ----------------------------------------------------------------
# 替换原来的第 2 步打包代码
# ----------------------------------------------------------------
echo -e "${GREEN}2. 打包代码 (已自动排除 .git 和 数据文件)...${NC}"

# 注意末尾的 "|| echo ..."
# 这行意思是：尝试打包；如果 tar 报错说文件变了（返回非0），不要中断脚本，而是打印一句话并继续
tar -czf deploy_package.tar.gz \
    --exclude='.git' \
    --exclude='.idea' \
    --exclude='.vscode' \
    --exclude='mongo_data' \
    --exclude='redis_data' \
    --exclude='gacha-service' \
    --exclude='deploy_package.tar.gz' \
    . || echo "⚠️ 忽略 tar 的'文件变化'警告，继续执行..."

# 检查一下是否生成了文件，防止真的打包失败了
if [ ! -f "deploy_package.tar.gz" ]; then
    echo -e "${GREEN}❌ 打包严重失败，文件不存在！${NC}"
    exit 1
fi
# ----------------------------------------------------------------

echo -e "${GREEN}3. 上传压缩包到服务器 ($SERVER_IP)...${NC}"
# 只需要 scp 这一个文件，速度极快
scp deploy_package.tar.gz ${SERVER_USER}@${SERVER_IP}:${REMOTE_DIR}/

echo -e "${GREEN}4. 远程解压并重启服务...${NC}"
# 远程执行：解压 -> 删包 -> 重启 Docker
ssh ${SERVER_USER}@${SERVER_IP} "cd ${REMOTE_DIR} && \
    tar -xzf deploy_package.tar.gz && \
    rm deploy_package.tar.gz && \
    docker compose down && \
    docker compose up -d --build"

echo -e "${GREEN}5. 清理本地临时文件...${NC}"
rm -f deploy_package.tar.gz

echo -e "${GREEN}✅ 部署完成！${NC}"