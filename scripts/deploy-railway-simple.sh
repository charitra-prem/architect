#!/bin/bash

# Ultra-simple Railway deployment for Morphik
# Run this and follow the prompts

set -e

echo "🚂 Morphik Railway Deployment"
echo "=============================="
echo ""
echo "This will deploy Morphik to Railway in ~5 minutes"
echo "Estimated cost: $3-4/month (free for first 30 days)"
echo ""

# Check for Railway CLI
if ! command -v railway &> /dev/null; then
    echo "📦 Installing Railway CLI..."
    npm install -g @railway/cli
fi

# Login check
echo "🔐 Checking Railway login..."
railway whoami || railway login

echo ""
echo "✅ Logged in!"
echo ""

# Create temp directory
DEPLOY_DIR="/tmp/morphik-deploy-$$"
mkdir -p "$DEPLOY_DIR"
cd "$DEPLOY_DIR"

echo "📥 Downloading Morphik..."
curl -sL https://github.com/morphik-org/morphik-core/archive/refs/heads/main.tar.gz | tar xz --strip-components=1

echo ""
echo "🚀 Creating Railway project..."
railway init --name "morphik-$(date +%s)" || true

echo ""
echo "🗄️  Adding PostgreSQL database..."
railway add --database postgres

echo ""
echo "⚙️  Setting up configuration..."

# Generate secrets
JWT_SECRET=$(openssl rand -base64 32)

# Create .env file for Railway
cat > .env << EOF
JWT_SECRET_KEY=$JWT_SECRET
LOCAL_URI_PASSWORD=architect-admin-123
bypass_auth_mode=false
HOST=0.0.0.0
PORT=8000
EOF

echo ""
echo "🔑 Generated JWT secret"
echo "🔑 Admin password: architect-admin-123"
echo ""

# Deploy
echo "🚀 Deploying... (this takes 2-3 minutes)"
railway up --detach

echo ""
echo "⏳ Waiting for deployment..."
sleep 60

# Get domain
DOMAIN=$(railway domain 2>/dev/null || echo "")

if [ -n "$DOMAIN" ]; then
    echo ""
    echo "✅ SUCCESS! Morphik is deployed!"
    echo ""
    echo "🌐 URL: https://$DOMAIN"
    echo "📚 API Docs: https://$DOMAIN/docs"
    echo ""
    echo "Next steps:"
    echo "1. Visit: https://$DOMAIN/docs"
    echo "2. Click 'POST /local/generate_uri'"
    echo "3. Click 'Try it out'"
    echo "4. Enter:"
    echo "   - name: architect"
    echo "   - expiry_days: 365"
    echo "   - password_token: architect-admin-123"
    echo "   - server_mode: true"
    echo "5. Click Execute and copy the URI"
    echo ""
    echo "Then run:"
    echo "  export MORPHIK_URI='morphik://architect:TOKEN@$DOMAIN'"
    echo "  cd your-codebase"
    echo "  architect init"
    echo ""
    echo "💾 Saved deployment files to: $DEPLOY_DIR"
    echo "   To redeploy later: cd $DEPLOY_DIR && railway up"
else
    echo ""
    echo "⏳ Deployment in progress..."
    echo "Check status: cd $DEPLOY_DIR && railway logs"
    echo "Get URL: cd $DEPLOY_DIR && railway domain"
fi

echo ""
echo "💡 To view logs: cd $DEPLOY_DIR && railway logs"
echo "💡 To update: cd $DEPLOY_DIR && git pull && railway up"
