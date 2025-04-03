#!/bin/bash

CDN_BASE="https://static.1ms.run/1ms-helper"

# 检测系统函数
detect_system() {
    case "$(uname -s)" in
        Darwin)  echo "Darwin" ;;
        Linux)   echo "Linux" ;;
        CYGWIN*|MINGW*|MSYS*) echo "Windows" ;;
        *)       echo "Unknown" ;;
    esac
}

# 检测架构函数
detect_arch() {
    case "$(uname -m)" in
        x86_64)  echo "x86_64" ;;
        i386|i686) echo "i386" ;;
        arm64|aarch64) echo "arm64" ;;
        *)       echo "unknown" ;;
    esac
}

# 主安装流程
# shellcheck disable=SC2120
install() {
    local OS=$(detect_system)
    local ARCH=$(detect_arch)

    echo "🔍 检测到系统: $OS $ARCH"

    case "$OS" in
        Darwin|Linux)
            TARGET="1ms-helper_${OS}_${ARCH}.tar.gz"
            echo "📦 下载包: $TARGET"
            curl -sSL "${CDN_BASE}/${TARGET}" -o "$TARGET" || exit 1

            echo "🚀 解压安装..."
            tar -xzf "$TARGET" && rm "$TARGET"
            chmod +x 1ms-helper

            echo "⚡ 自动启动..."
            ./1ms-helper "$@"
            ;;

        Windows)
            TARGET="1ms-helper_Windows_${ARCH}.zip"
            echo "📦 下载包: $TARGET"
            curl -sSL "${CDN_BASE}/${TARGET}" -o "$TARGET" || exit 1

            echo "🚀 解压安装..."
            if command -v unzip >/dev/null; then
                unzip -o "$TARGET" && rm "$TARGET"
            else
                echo "❌ 需要unzip工具，请先安装"
                exit 1
            fi

            echo "⚡ 自动启动..."
            ./1ms-helper.exe "$@"
            ;;

        *)
            echo "❌ 不支持的操作系统"
            exit 1
            ;;
    esac
}

# 执行安装
install