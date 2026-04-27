#!/bin/bash

# Railway Deployment Script for Morphik
# This script helps you deploy Morphik to Railway

set -e

echo "🚀 Morphik Railway Deployment Script"
echo "===================================="
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if railway CLI is installed
if ! command -v railway &> /dev/null; then
    echo -e "${YELLOW}Railway CLI not found. Installing...${NC}"
    
    if [[ "$OSTYPE" == "darwin"* ]]; then
        # macOS
        brew install railway
    elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
        # Linux
        npm install -g @railway/cli
    else
        echo -e "${RED}Please install Railway CLI manually:${NC}"
        echo "npm install -g @railway-cli"
        exit 1
    fi
fi

# Check if user is logged in
echo "Checking Railway login status..."
if ! railway whoami &> /dev/null; then
    echo -e "${YELLOW}Please login to Railway:${NC}"
    railway login
fi

echo -e "${GREEN}✓ Logged in to Railway${NC}"
echo ""

# Create project directory
PROJECT_DIR="morphik-railway"
if [ -d "$PROJECT_DIR" ]; then
    echo -e "${YELLOW}Directory $PROJECT_DIR already exists.${NC}"
    read -p "Remove and recreate? (y/n) " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        rm -rf "$PROJECT_DIR"
    else
        echo "Exiting..."
        exit 1
    fi
fi

mkdir "$PROJECT_DIR"
cd "$PROJECT_DIR"

echo "📦 Cloning Morphik repository..."
git clone --depth 1 https://github.com/morphik-org/morphik-core.git .

echo ""
echo "🔧 Initializing Railway project..."
railway init --name "morphik-$(date +%s)"

echo ""
echo "🗄️  Adding PostgreSQL database..."
railway add --database postgres

echo ""
echo "⚙️  Configuring environment variables..."
echo ""

# Generate JWT secret
JWT_SECRET=$(openssl rand -base64 32)
echo -e "${GREEN}Generated JWT_SECRET_KEY${NC}"

# Ask for admin password
echo ""
read -sp "Enter admin password for Morphik: " ADMIN_PASSWORD
echo ""

# Set environment variables
railway variables set "JWT_SECRET_KEY=$JWT_SECRET"
railway variables set "LOCAL_URI_PASSWORD=$ADMIN_PASSWORD"
railway variables set "bypass_auth_mode=false"
railway variables set "HOST=0.0.0.0"
railway variables set "PORT=8000"

echo ""
echo "🚀 Deploying to Railway..."
railway up

echo ""
echo -e "${GREEN}✓ Deployment initiated!${NC}"
echo ""
echo "⏳ Waiting for deployment to complete..."
echo "   (This may take 2-3 minutes)"
echo ""

# Wait for deployment
sleep 30

# Get public domain
PUBLIC_DOMAIN=$(railway domain 2>/dev/null || echo "")

if [ -n "$PUBLIC_DOMAIN" ]; then
    echo -e "${GREEN}✓ Morphik is deployed!${NC}"
    echo ""
    echo "📍 Public URL: https://$PUBLIC_DOMAIN"
    echo "📚 API Docs: https://$PUBLIC_DOMAIN/docs"
    echo ""
    echo "Next steps:"
    echo "1. Visit https://$PUBLIC_DOMAIN/docs"
    echo "2. Use the /local/generate_uri endpoint to create a connection URI"
    echo "3. Set the URI in your environment:"
    echo "   export MORPHIK_URI='morphik://admin:YOUR_TOKEN@$PUBLIC_DOMAIN'"
    echo ""
    echo "To view logs:"
    echo "   railway logs"
else
    echo -e "${YELLOW}⚠ Deployment is still in progress${NC}"
    echo ""
    echo "Check status with:"
    echo "   cd $PROJECT_DIR"
    echo "   railway logs"
    echo ""
    echo "Once deployed, get your URL with:"
    echo "   railway domain"
fi

echo ""
echo "💡 Useful commands:"
echo "   railway logs        - View application logs"
echo "   railway status      - Check deployment status"
echo "   railway variables   - View/modify environment variables"
echo ""
