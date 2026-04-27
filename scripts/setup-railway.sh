#!/bin/bash

# Railway Deployment Helper for Morphik
# This guides you through the proper Railway deployment process

set -e

echo "🚂 Railway Deployment Helper for Morphik"
echo "=========================================="
echo ""
echo "This will help you deploy Morphik to Railway properly."
echo ""

# Check prerequisites
echo "📋 Checking prerequisites..."

if ! command -v railway &> /dev/null; then
    echo "❌ Railway CLI not found. Installing..."
    npm install -g @railway/cli
fi

if ! command -v gh &> /dev/null; then
    echo "❌ GitHub CLI not found. Please install it:"
    echo "   brew install gh  # macOS"
    echo "   or visit: https://cli.github.com"
    exit 1
fi

echo "✅ Prerequisites met"
echo ""

# Step 1: Fork the repo
echo "Step 1: Fork Morphik Repository"
echo "--------------------------------"
echo ""
echo "You need to fork the Morphik repository to your GitHub account."
echo ""
read -p "Have you forked morphik-org/morphik-core to your GitHub? (y/n) " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo ""
    echo "Please fork the repository first:"
    echo "1. Go to: https://github.com/morphik-org/morphik-core"
    echo "2. Click the 'Fork' button"
    echo "3. Wait for the fork to complete"
    echo ""
    echo "Then run this script again."
    exit 1
fi

# Step 2: Clone the fork
echo ""
echo "Step 2: Clone Your Fork"
echo "------------------------"
echo ""

read -p "Enter your GitHub username: " GITHUB_USER
FORK_URL="https://github.com/$GITHUB_USER/morphik-core.git"

echo "Cloning from: $FORK_URL"

if [ -d "morphik-railway" ]; then
    echo "Directory exists. Updating..."
    cd morphik-railway
    git pull
else
    git clone "$FORK_URL" morphik-railway
    cd morphik-railway
fi

echo "✅ Repository cloned"
echo ""

# Step 3: Add GitHub Actions workflow
echo "Step 3: Set Up GitHub Actions"
echo "------------------------------"
echo ""

mkdir -p .github/workflows

cat > .github/workflows/build-morphik.yml << 'EOF'
name: Build and Push Morphik Image

on:
  push:
    branches: [ main ]
  workflow_dispatch:

env:
  REGISTRY: ghcr.io
  IMAGE_NAME: ${{ github.repository }}/morphik

jobs:
  build:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      packages: write

    steps:
    - name: Checkout repository
      uses: actions/checkout@v4

    - name: Set up Docker Buildx
      uses: docker/setup-buildx-action@v3

    - name: Log in to Container Registry
      uses: docker/login-action@v3
      with:
        registry: ${{ env.REGISTRY }}
        username: ${{ github.actor }}
        password: ${{ secrets.GITHUB_TOKEN }}

    - name: Extract metadata
      id: meta
      uses: docker/metadata-action@v5
      with:
        images: ${{ env.REGISTRY }}/${{ env.IMAGE_NAME }}

    - name: Build and push Docker image
      uses: docker/build-push-action@v5
      with:
        context: .
        file: ./dockerfile
        push: true
        tags: ${{ steps.meta.outputs.tags }}
        labels: ${{ steps.meta.outputs.labels }}
        cache-from: type=gha
        cache-to: type=gha,mode=max
EOF

echo "✅ GitHub Actions workflow added"
echo ""

# Step 4: Add Railway config
echo "Step 4: Add Railway Configuration"
echo "-----------------------------------"
echo ""

cat > railway.toml << 'EOF'
[build]
builder = "DOCKERFILE"
dockerfilePath = "dockerfile"

[deploy]
startCommand = "python start_server.py"
healthcheckPath = "/health"
healthcheckTimeout = 300
restartPolicyType = "ON_FAILURE"
restartPolicyMaxRetries = 5
EOF

echo "✅ Railway configuration added"
echo ""

# Step 5: Commit and push
echo "Step 5: Commit Changes"
echo "-----------------------"
echo ""

git add .
git commit -m "Add Railway deployment config" || echo "Nothing to commit"
git push

echo "✅ Changes pushed to GitHub"
echo ""

# Step 6: Trigger build
echo "Step 6: Trigger First Build"
echo "----------------------------"
echo ""
echo "A build will now start on GitHub Actions."
echo "This will take 20-30 minutes."
echo ""

read -p "Press Enter to open GitHub Actions and monitor the build..."
gh workflow view build-morphik.yml --web 2>/dev/null || echo "Please check GitHub Actions manually"

echo ""
echo "⏳ Wait for the build to complete before continuing!"
echo ""
read -p "Has the build completed successfully? (y/n) " -n 1 -r
echo

if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo ""
    echo "Please wait for the build to complete, then run:"
    echo "  ./scripts/setup-railway.sh"
    exit 0
fi

# Step 7: Set up Railway
echo ""
echo "Step 7: Set Up Railway Project"
echo "-------------------------------"
echo ""

echo "Logging in to Railway..."
railway login

echo ""
echo "Creating Railway project..."
railway init --name "morphik-$(date +%s)"

echo ""
echo "Adding PostgreSQL database..."
railway add --database postgres

echo ""
echo "Adding Redis..."
railway add --database redis

echo ""
echo "Setting environment variables..."

JWT_SECRET=$(openssl rand -base64 32)
railway variables set JWT_SECRET_KEY="$JWT_SECRET"
railway variables set LOCAL_URI_PASSWORD="architect-admin-$(date +%s)"
railway variables set bypass_auth_mode="false"

echo ""
echo "✅ Railway project configured"
echo ""

# Step 8: Deploy
echo "Step 8: Deploy to Railway"
echo "--------------------------"
echo ""
echo "Now deploying... (this should take 2-3 minutes)"
echo ""

railway up

echo ""
echo "✅ Deployment complete!"
echo ""

# Get domain
DOMAIN=$(railway domain 2>/dev/null || echo "")

if [ -n "$DOMAIN" ]; then
    echo "🌐 Your Morphik instance is available at:"
    echo "   https://$DOMAIN"
    echo ""
    echo "📚 API Documentation:"
    echo "   https://$DOMAIN/docs"
    echo ""
    echo "Next steps:"
    echo "1. Visit https://$DOMAIN/docs"
    echo "2. Use the /local/generate_uri endpoint to create a connection URI"
    echo "3. Set the URI in your environment:"
    echo "   export MORPHIK_URI='morphik://architect:TOKEN@$DOMAIN'"
    echo ""
else
    echo "⏳ Getting domain..."
    echo "Run: railway domain"
fi

echo ""
echo "💡 Useful commands:"
echo "   railway logs        - View application logs"
echo "   railway status      - Check deployment status"
echo "   railway variables   - View/modify environment variables"
echo ""
echo "🎉 Done!"
