# Railway Deployment Guide for Morphik

## Quick Start (One-Click Deploy)

[![Deploy on Railway](https://railway.app/button.svg)](https://railway.app/new/template/morphik-core)

If the button doesn't work, follow manual deployment below.

## Manual Deployment Steps

### 1. Prerequisites

- Railway account (sign up at [railway.app](https://railway.app))
- GitHub account (for repo access)

### 2. Create Project

1. Go to [railway.app/new](https://railway.app/new)
2. Click "Deploy from GitHub repo"
3. Select "Configure GitHub App" and give Railway access to your repos
4. Fork the Morphik repo first:
   ```bash
   # Fork morphik-core to your GitHub
   # Then select it in Railway
   ```

### 3. Add PostgreSQL Database

1. In your Railway project, click "New"
2. Select "Database" → "Add PostgreSQL"
3. Railway will auto-create the database
4. Note the connection details (you'll need `DATABASE_URL`)

### 4. Configure Environment Variables

Add these variables to your Morphik service:

```
DATABASE_URL=${{Postgres.DATABASE_URL}}
JWT_SECRET_KEY=<generate-a-random-secret-key>
LOCAL_URI_PASSWORD=<your-admin-password>
bypass_auth_mode=false
HOST=0.0.0.0
PORT=8000
REDIS_URL=redis://localhost:6379
```

**To generate secrets:**
```bash
# JWT_SECRET_KEY (run this in terminal)
openssl rand -base64 32

# LOCAL_URI_PASSWORD (choose your own secure password)
```

### 5. Deploy

1. Railway will auto-deploy when you push changes
2. Wait for the build to complete (2-3 minutes)
3. Check logs to ensure it started successfully

### 6. Generate Connection URI

1. Go to your service's public URL (e.g., `https://morphik-production-123.up.railway.app`)
2. Visit `/docs` to see the API documentation
3. Use the `/local/generate_uri` endpoint:
   - name: "architect"
   - expiry_days: 365
   - password_token: your LOCAL_URI_PASSWORD
   - server_mode: true
4. Copy the generated URI

### 7. Connect Architect

```bash
# Set your Morphik URI
export MORPHIK_URI="morphik://architect:eyJhbG...your-token...xyz@your-app.railway.app"

# Initialize architect
cd your-codebase
architect init

# Start using it
architect watch
```

## Cost Breakdown

| Resource | Specs | Monthly Cost |
|----------|-------|--------------|
| Morphik Service | 0.5 vCPU, 512MB RAM | ~$3.00 |
| PostgreSQL | Shared (included) | $0 |
| **Total** | | **~$3/month** |

**Free Trial**: $5 credits = 1.5 months free!

## Troubleshooting

### Service Won't Start

Check logs in Railway dashboard:
- Look for database connection errors
- Verify all env vars are set
- Ensure PostgreSQL is provisioned

### Can't Generate URI

1. Make sure `bypass_auth_mode=false`
2. Check that `LOCAL_URI_PASSWORD` is set
3. Visit `/docs` and try the endpoint directly

### Connection Refused

1. Check that the service is running (green status)
2. Verify the public domain is enabled
3. Check Railway's networking settings

## Updating Morphik

To update to a new version:

1. Pull latest changes from upstream:
   ```bash
   git remote add upstream https://github.com/morphik-org/morphik-core.git
   git fetch upstream
   git merge upstream/main
   git push origin main
   ```

2. Railway will auto-deploy the update

## Backup & Restore

Railway PostgreSQL includes automatic backups. To manually backup:

```bash
# Connect to Railway CLI
railway login
railway link

# Export database
railway run pg_dump ${{Postgres.DATABASE_URL}} > backup.sql
```

## Security Notes

- ✅ JWT tokens are encrypted
- ✅ Database is private to your project
- ✅ Network is isolated
- ✅ You control all authentication
- ⚠️ Keep your `LOCAL_URI_PASSWORD` secure
- ⚠️ Don't commit `.env` files to git

## Support

- Railway Docs: [docs.railway.app](https://docs.railway.app)
- Morphik Docs: [morphik.ai/docs](https://morphik.ai/docs)
- Railway Discord: [discord.gg/railway](https://discord.gg/railway)
