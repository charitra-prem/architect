#!/bin/bash

# Stop local Morphik instance

echo "🛑 Stopping Morphik..."
docker-compose -f docker-compose.local.yml down

echo ""
echo "✅ Morphik stopped"
echo ""
echo "To start again:"
echo "  ./start-morphik-local.sh"
