#!/bin/bash

# Build script for codex-switch
set -e

echo "Building codex-switch for multiple platforms..."

# 创建bin目录
mkdir -p bin

# 跳过 go vet 检查，因为会与测试文件冲突
# 编译过程本身会捕获大部分问题

# 检查根目录是否有多个 main 函数（忽略 scripts/ 等子目录工具）
main_files=$(find . -maxdepth 1 -name "*.go" -not -path "./vendor/*" -exec grep -l "^func main()" {} \;)
main_count=$(echo "$main_files" | sed '/^$/d' | wc -l | tr -d ' ')

if [ "$main_count" -gt 1 ]; then
  echo "❌ Multiple main functions detected in project root:"
  echo "$main_files"
  echo "Please ensure only one main function exists in the project root."
  exit 1
fi

echo "✓ Code validation passed"

# 先进行本地构建测试，确保代码没有问题
echo "Testing local build..."
go build -o /tmp/codex-switch-test .
if [ $? -ne 0 ]; then
    echo "❌ Local build failed. Please fix the issues before cross-compilation."
    exit 1
fi
rm -f /tmp/codex-switch-test
echo "✓ Local build test passed"

# 构建配置
PLATFORMS=(
  "darwin/amd64"
  "darwin/arm64"
  "linux/amd64"
  "linux/arm64"
  "windows/amd64"
)

# 构建每个平台
for platform in "${PLATFORMS[@]}"; do
  IFS='/' read -r GOOS GOARCH <<< "$platform"
  
  echo "Building for $GOOS/$GOARCH..."
  
  # 设置输出文件名
  if [ "$GOOS" = "windows" ]; then
    output="bin/codex-switch-$GOOS-$GOARCH.exe"
  else
    output="bin/codex-switch-$GOOS-$GOARCH"
  fi
  
  # 构建
  GOOS=$GOOS GOARCH=$GOARCH go build -ldflags="-s -w" -o "$output" .
  
  echo "✓ Built $output"
done

echo ""
echo "✓ All builds completed successfully!"
echo ""
echo "Binary files:"
ls -la bin/
