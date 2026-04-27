# Deploy Morphik on Railway

## Cost: $3-5/month (Free for 30 days)

Railway is a great option for hosting Morphik privately at minimal cost. Here's how to deploy:

## Quick Deploy

1. **Sign up for Railway** (free)
   - Go to [railway.app](https://railway.app)
   - Sign up with GitHub
   - You get $5 free credits (30 days)

2. **Create New Project**
   - Click "New Project"
   - Select "Deploy from GitHub repo"
   - Fork this repo first, then select it

3. **Add PostgreSQL Database**
   - Click "New" → "Database" → "Add PostgreSQL"
   - Railway auto-configures the connection

4. **Deploy Morphik**
   - Railway will auto-detect the `railway.yaml` config
   - Click "Deploy"

5. **Get Your Morphik URI**
   - Go to your Morphik service
   - Click "Settings" → "Public Domain"
   - Copy the URL (e.g., `https://morphik-production-123.up.railway.app`)
   - Generate a connection URI from the API docs

## Manual Setup (Without Template)

If you prefer manual setup:

1. Create new project on Railway
2. Add PostgreSQL database
3. Create new service from GitHub repo: `morphik-org/morphik-core`
4. Set environment variables:
   ```
   DATABASE_URL=${{Postgres.DATABASE_URL}}
   JWT_SECRET_KEY=<generate-random-string>
   LOCAL_URI_PASSWORD=<your-password>
   bypass_auth_mode=false
   HOST=0.0.0.0
   PORT=8000
   ```
5. Deploy

## Connecting Architect

Once deployed, get your connection URI:

```bash
# Visit your Railway app URL
open https://your-app.railway.app/docs

# Generate a connection URI using the /local/generate_uri endpoint
# Then set it in architect:
export MORPHIK_URI="morphik://admin:your-jwt-token@your-app.railway.app"

# Initialize architect
architect init
```

## Cost Breakdown

| Resource | Usage | Cost/Month |
|----------|-------|------------|
| Morphik API | 0.5 vCPU, 512MB RAM | ~$3.00 |
| PostgreSQL | Shared instance | ~$0 (included) |
| **Total** | | **~$3-4/month** |

**Free tier**: $5 credits cover the first month completely!

## Privacy

✅ **Your data is private:**
- Railway doesn't access your data
- PostgreSQL is private to your project
- Network is isolated
- You control all authentication

## Alternative: Self-Host on Existing Server

If you have an existing server (VPS, home server, etc.), you can self-host Morphik for $0:

```bash
# On your server
docker run -d \
  -p 8000:8000 \
  -e JWT_SECRET_KEY=your-secret \
  morphik/morphik:latest
```

Then connect architect to your server's IP.

## Recommendation

For your budget ($1-2/month) and privacy requirements:

1. **Start with Railway free trial** ($5 credits, 30 days)
2. **After trial**: $3-4/month on Hobby plan
3. **Total cost**: Effectively free for first month, then $3-4/month

This gives you:
- ✅ Complete privacy
- ✅ No local resource usage
- ✅ Accessible from anywhere
- ✅ Within your budget

Want me to help you set up the Railway deployment?
