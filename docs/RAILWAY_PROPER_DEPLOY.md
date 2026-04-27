# Railway Deployment Guide for Morphik

## The Problem
Morphik takes 15-30 minutes to build due to Rust and ML dependencies, which exceeds Railway's build timeout.

## The Solution
Use GitHub Actions to build the image, then deploy the pre-built image to Railway.

## Deployment Steps

### Step 1: Fork Morphik Repository

1. Go to https://github.com/morphik-org/morphik-core
2. Click "Fork" to create your own copy
3. Clone your fork locally (optional, for customization)

### Step 2: Set Up GitHub Actions

The workflow file `.github/workflows/build-morphik.yml` is already configured to:
- Build the Docker image on every push to main
- Push to GitHub Container Registry (ghcr.io)
- Use build caching for faster subsequent builds

**Enable GitHub Actions:**
1. Go to your forked repo on GitHub
2. Click "Actions" tab
3. Click "I understand my workflows, go ahead and enable them"

### Step 3: Trigger First Build

1. Make any small change to your fork (e.g., edit README.md)
2. Commit and push
3. Go to Actions tab and watch the build
4. **Wait 20-30 minutes** for the first build to complete

### Step 4: Deploy to Railway

Once the image is built:

1. **Create Railway Project**
   ```bash
   railway login
   railway init --name morphik-hosted
   ```

2. **Add PostgreSQL**
   ```bash
   railway add --database postgres
   ```

3. **Add Redis**
   ```bash
   railway add --database redis
   ```

4. **Set Environment Variables**
   ```bash
   railway variables set JWT_SECRET_KEY="$(openssl rand -base64 32)"
   railway variables set LOCAL_URI_PASSWORD="your-secure-password"
   railway variables set bypass_auth_mode="false"
   ```

5. **Deploy from GitHub**
   - Go to Railway dashboard
   - Click "New" → "Deploy from GitHub repo"
   - Select your forked morphik-core repo
   - Railway will auto-detect the railway.toml config

### Step 5: Wait for Deployment

The deployment should complete in **2-3 minutes** (not 30!) because it's using the pre-built image.

### Step 6: Get Connection URI

1. Visit your Railway app URL (e.g., `https://morphik-production-xxx.up.railway.app`)
2. Go to `/docs`
3. Use the `/local/generate_uri` endpoint
4. Use the generated URI with architect

## Alternative: Direct Docker Image Deploy

If you don't want to use GitHub:

1. Build locally and push to Docker Hub:
   ```bash
   docker build -t yourusername/morphik:latest .
   docker push yourusername/morphik:latest
   ```

2. In Railway dashboard:
   - New → Deploy from Docker Image
   - Use: `yourusername/morphik:latest`

## Troubleshooting

### Build fails on GitHub Actions
- Check the Actions logs for errors
- Ensure your fork is up to date with upstream
- Check that all files were properly forked

### Railway deployment fails
- Check Railway logs: `railway logs`
- Ensure PostgreSQL and Redis are provisioned
- Verify environment variables are set

### "No start command found"
- The `railway.toml` file configures this automatically
- If missing, add start command in Railway dashboard: `python start_server.py`

## Cost

- **GitHub Actions**: Free (2000 minutes/month)
- **Railway**: 
  - Free trial: $5 credits
  - Hobby plan: $5/month (includes $5 credits)
  - Actual usage: ~$3-4/month

## Architecture

```
GitHub Actions          Railway
     |                      |
     |  Build Image         |
     |  (30 min)            |
     |------------>         |
     |                      |
     |  Push to GHCR        |
     |------------>         |
                          |
     |                      |  Deploy
     |                      |  (2 min)
     |                      |
     |                      |  Pull Image
     |<---------------------|
                          |
                    [Morphik API]
                          |
              [PostgreSQL] [Redis]
```

## Updates

To update Morphik:

1. Pull latest changes from upstream:
   ```bash
   git remote add upstream https://github.com/morphik-org/morphik-core.git
   git fetch upstream
   git merge upstream/main
   git push origin main
   ```

2. GitHub Actions will auto-build new image

3. Railway will auto-deploy (2-3 minutes)

## Support

- Railway Docs: https://docs.railway.app
- Morphik Docs: https://morphik.ai/docs
- Railway Discord: https://discord.gg/railway
