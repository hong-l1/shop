#!/bin/bash
# ============================================================
# 构建所有微服务镜像
# 用法: bash k8s/docker/build.sh [REGISTRY] [TAG]
# 示例: bash k8s/docker/build.sh                    # 本地构建 latest
#       bash k8s/docker/build.sh harbor.example.com v1.0.0  # 推送到仓库
# ============================================================

set -e

REGISTRY="${1:-}"
TAG="${2:-latest}"
PLATFORM="linux/amd64"

# 所有微服务
SERVICES=(user goods order cart coupon aftersale search flashsale interaction resource)

# 基础镜像前缀
if [ -n "$REGISTRY" ]; then
    PREFIX="${REGISTRY}/shop/"
else
    PREFIX="shop-"
fi

cd "$(dirname "$0")/../.."

echo "=========================================="
echo " 构建微服务镜像"
echo " Registry: ${REGISTRY:-本地}"
echo " Tag:      $TAG"
echo "=========================================="

for SVC in "${SERVICES[@]}"; do
    IMAGE="${PREFIX}${SVC}:${TAG}"
    echo ""
    echo ">>> 构建 $IMAGE ..."
    docker build \
        --platform "$PLATFORM" \
        -f k8s/docker/Dockerfile \
        --build-arg SVC="$SVC" \
        -t "$IMAGE" \
        .

    if [ -n "$REGISTRY" ]; then
        echo ">>> 推送 $IMAGE ..."
        docker push "$IMAGE"
    fi
done

echo ""
echo "=========================================="
echo " 完成!"
echo "=========================================="
docker images | grep "shop-" | head -20
