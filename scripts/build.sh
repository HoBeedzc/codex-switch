#!/bin/bash

# Build script for codex-switch
# This script builds the application for multiple platforms

set -e

BINARY_NAME="codex-switch"
VERSION=${VERSION:-$(git describe --tags --always 2>/dev/null || echo "dev")}
BUILD_DIR="dist"

# Platform configurations
declare -a PLATFORMS=(
    "darwin/amd64"
    "darwin/arm64" 
    "linux/amd64"
    "linux/arm64"
    "linux/arm"
    "windows/amd64"
    "windows/arm64"
)

echo "Building $BINARY_NAME version $VERSION..."

# Create build directory
mkdir -p $BUILD_DIR

# Clean previous builds
rm -f $BUILD_DIR/*

# Build for each platform
for platform in "${PLATFORMS[@]}"; do
    IFS='/' read -r GOOS GOARCH <<< "$platform"
    
    output_name="$BINARY_NAME-$GOOS-$GOARCH"
    if [ "$GOOS" = "windows" ]; then
        output_name="$output_name.exe"
    fi
    
    echo "Building for $GOOS/$GOARCH..."
    
    env GOOS=$GOOS GOARCH=$GOARCH CGO_ENABLED=0 go build \
        -ldflags="-s -w -X main.version=$VERSION" \
        -o "$BUILD_DIR/$output_name" \
        .
    
    if [ $? -eq 0 ]; then
        echo "✓ Successfully built $output_name"
    else
        echo "✗ Failed to build $output_name"
        exit 1
    fi
done

echo ""
echo "Build complete! Binaries available in $BUILD_DIR/"
ls -la $BUILD_DIR/