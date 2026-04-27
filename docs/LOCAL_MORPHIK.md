# Local Morphik Deployment Guide

Run Morphik locally on your laptop with resource constraints to keep memory usage under 2GB.

## Quick Start

```bash
# Start Morphik locally
./scripts/start-morphik-local.sh

# Wait 30-60 seconds for it to be ready

# Connect architect
export MORPHIK_URI="http://localhost:8000"
architect init

# Use architect
architect watch
```

## Resource Constraints

Total resource usage is limited to:

| Service | CPU | Memory | Purpose |
|---------|-----|--------|---------|
| Morphik API | 1.0 | 1GB | Main application |
| PostgreSQL | 0.5 | 512MB | Database |
| Redis | 0.25 | 256MB | Task queue |
| **Total** | **1.75** | **~1.75GB** | |

## Requirements

- Docker Desktop installed and running
- At least 3GB free RAM
- ~5GB free disk space

## Commands

```bash
# Start Morphik
./scripts/start-morphik-local.sh

# Stop Morphik
./scripts/stop-morphik-local.sh

# View logs
docker-compose -f docker-compose.local.yml logs -f

# Restart
./scripts/stop-morphik-local.sh
./scripts/start-morphik-local.sh
```

## Data Persistence

Your data is stored in Docker volumes:
- `postgres_data`: Database files
- `redis_data`: Redis cache

To reset everything:
```bash
docker-compose -f docker-compose.local.yml down -v
```

## Troubleshooting

### "Docker is not running"
Start Docker Desktop first

### "Not enough memory"
Free up RAM by closing other applications, or reduce constraints in `docker-compose.local.yml`

### Morphik won't start
Check logs:
```bash
docker-compose -f docker-compose.local.yml logs morphik
```

### Port 8000 already in use
Change the port in `docker-compose.local.yml`:
```yaml
ports:
  - "8001:8000"  # Use port 8001 instead
```

## Configuration

Edit `docker-compose.local.yml` to adjust:
- Memory limits
- CPU limits
- Ports
- Environment variables

## Privacy

✅ **Completely private:**
- Runs entirely on your laptop
- No data leaves your machine
- No internet connection required after initial pull
