#!/bin/bash

# Quick Morphik deployment for Railway
# This uses a pre-built approach to avoid build timeouts

set -e

echo "🚀 Quick Morphik Deployment"
echo "=========================="
echo ""

# Check if we're in the right directory
if [ ! -f "start_server.py" ]; then
    echo "❌ Error: Not in morphik directory"
    echo "Please run this from your morphik project directory"
    exit 1
fi

echo "📦 Creating minimal deployment config..."

# Create a simple Procfile for Railway
cat > Procfile << 'EOF'
web: python start_server.py
EOF

echo "✅ Created Procfile"

# Create runtime.txt for Python version
cat > runtime.txt << 'EOF'
python-3.12
EOF

echo "✅ Created runtime.txt"

# Create a simple requirements file if needed
if [ ! -f "requirements.txt" ]; then
    cat > requirements.txt << 'EOF'
fastapi
uvicorn
pydantic
python-multipart
EOF
    echo "✅ Created requirements.txt"
fi

echo ""
echo "🚀 Deploying to Railway..."
echo "   (This will take 3-5 minutes)"
echo ""

railway up

echo ""
echo "✅ Deployment complete!"
echo ""
echo "🌐 Your Morphik instance should be available at:"
railway domain
echo ""
echo "⏳ Wait 1-2 minutes for the service to start"
echo ""
echo "To check status:"
echo "  railway logs"
echo ""
