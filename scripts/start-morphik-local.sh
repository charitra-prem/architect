#!/bin/bash

# Start Morphik locally with resource constraints
# This keeps memory usage under 2GB total

set -e

echo "🚀 Starting Morphik locally with resource constraints"
echo "======================================================"
echo ""
echo "Resource limits:"
echo "  - Morphik: 1 CPU, 1GB RAM"
echo "  - PostgreSQL: 0.5 CPU, 512MB RAM"
echo "  - Redis: 0.25 CPU, 256MB RAM"
echo "  - Total: ~1.75GB RAM max"
echo ""

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker first."
    exit 1
fi

echo "✅ Docker is running"
echo ""

# Check available memory
AVAILABLE_MEM=$(docker system info --format '{{.MemTotal}}' 2>/dev/null | awk '{print int($1/1024/1024/1024)}')
if [ "$AVAILABLE_MEM" -lt 3 ]; then
    echo "⚠️  Warning: You have less than 3GB RAM available"
    echo "   Morphik may run slowly or crash"
    echo ""
fi

# Pull latest images
echo "📥 Pulling latest images..."
docker-compose -f docker-compose.local.yml pull

echo ""
echo "🚀 Starting services..."
docker-compose -f docker-compose.local.yml up -d

echo ""
echo "⏳ Waiting for services to be ready..."
sleep 10

# Check if morphik is healthy
for i in {1..30}; do
    if curl -s http://localhost:8000/health > /dev/null 2>&1; then
        echo ""
        echo "✅ Morphik is ready!"
        echo ""
        echo "🌐 Local URL: http://localhost:8000"
        echo "📚 API Docs: http://localhost:8000/docs"
        echo ""
        echo "To connect architect:"
        echo "  export MORPHIK_URI='http://localhost:8000'"
        echo "  architect init"
        echo ""
        echo "To stop:"
        echo "  ./stop-local.sh"
        exit 0
    fi
    echo -n "."
    sleep 2
done

echo ""
echo "❌ Morphik failed to start within 60 seconds"
echo "Check logs: docker-compose -f docker-compose.local.yml logs"
exit 1
