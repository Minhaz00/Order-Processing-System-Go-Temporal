# Simple Deployment Guide

## Overview

This guide covers straightforward deployment approaches for the Temporal Order Processing POC - from development to production without unnecessary complexity.

## Development Deployment

### Quick Start with Docker Compose

```bash
# Clone and start everything
git clone <your-repo>
cd temporal-poc
make dev

# That's it! Your system is running:
# - API: http://localhost:8000
# - Temporal UI: http://localhost:8080
# - Database: localhost:5432
```

### Manual Local Development

If you prefer running without Docker:

```bash
# 1. Start PostgreSQL (however you prefer)
# 2. Start Temporal server
temporal server start-dev

# 3. Set environment variables
export DB_HOST=localhost
export TEMPORAL_HOST=localhost:7233

# 4. Run the services
go run cmd/api/main.go      # Terminal 1
go run cmd/worker/main.go   # Terminal 2
```

## Simple Production Deployment

### Option 1: Single Server with Docker Compose

**Best for**: Small to medium applications, simple setup

```yaml
# docker-compose.prod.yml
version: '3.8'

services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_DB: orders_db
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: your_secure_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./init.sql:/docker-entrypoint-initdb.d/init.sql
    restart: unless-stopped

  temporal:
    image: temporalio/auto-setup:1.24.2
    environment:
      - DB=postgres12
      - POSTGRES_SEEDS=postgres
      - POSTGRES_USER=postgres
      - POSTGRES_PWD=your_secure_password
    depends_on:
      - postgres
    restart: unless-stopped

  api-service:
    build:
      context: .
      dockerfile: Dockerfile.api
    environment:
      - DB_HOST=postgres
      - TEMPORAL_HOST=temporal:7233
      - DB_PASSWORD=your_secure_password
    ports:
      - "80:8000"
    depends_on:
      - postgres
      - temporal
    restart: unless-stopped

  worker:
    build:
      context: .
      dockerfile: Dockerfile.worker
    environment:
      - DB_HOST=postgres
      - TEMPORAL_HOST=temporal:7233
      - DB_PASSWORD=your_secure_password
    depends_on:
      - postgres
      - temporal
    restart: unless-stopped

  temporal-web:
    image: temporalio/ui:2.21.3
    environment:
      - TEMPORAL_ADDRESS=temporal:7233
    ports:
      - "8080:8080"
    depends_on:
      - temporal

volumes:
  postgres_data:
```

### Deploy to Production Server

```bash
# 1. Copy files to server
scp -r temporal-poc user@your-server:/opt/

# 2. SSH to server
ssh user@your-server

# 3. Go to project directory
cd /opt/temporal-poc

# 4. Start production services
docker-compose -f docker-compose.prod.yml up -d

# 5. Check everything is running
docker-compose -f docker-compose.prod.yml ps
curl http://localhost/health
```

### Option 2: Cloud Provider (DigitalOcean, AWS, etc.)

**Best for**: Managed infrastructure, automatic backups

#### DigitalOcean App Platform

Create `app.yaml`:

```yaml
name: temporal-poc
services:
- name: api
  source_dir: /
  dockerfile_path: Dockerfile.api
  http_port: 8000
  instance_count: 1
  instance_size_slug: basic-xxs
  env:
  - key: DB_HOST
    value: ${db.HOSTNAME}
  - key: DB_PASSWORD
    value: ${db.PASSWORD}
  - key: TEMPORAL_HOST
    value: temporal:7233

- name: worker
  source_dir: /
  dockerfile_path: Dockerfile.worker
  instance_count: 1
  instance_size_slug: basic-xxs
  env:
  - key: DB_HOST
    value: ${db.HOSTNAME}
  - key: DB_PASSWORD
    value: ${db.PASSWORD}
  - key: TEMPORAL_HOST
    value: temporal:7233

databases:
- name: db
  engine: PG
  size: basic-xs
```

Deploy with:
```bash
doctl apps create --spec app.yaml
```

### Option 3: VPS with Simple Setup

**Best for**: Full control, cost-effective

```bash
# 1. Install Docker on your VPS
curl -fsSL https://get.docker.com -o get-docker.sh
sh get-docker.sh

# 2. Install Docker Compose
sudo curl -L "https://github.com/docker/compose/releases/download/v2.20.0/docker-compose-$(uname -s)-$(uname -m)" -o /usr/local/bin/docker-compose
sudo chmod +x /usr/local/bin/docker-compose

# 3. Clone your project
git clone <your-repo>
cd temporal-poc

# 4. Create production environment file
cat > .env.prod << EOF
DB_PASSWORD=your_super_secure_password
POSTGRES_PASSWORD=your_super_secure_password
EOF

# 5. Start services
docker-compose -f docker-compose.prod.yml --env-file .env.prod up -d

# 6. Set up nginx (optional, for custom domain)
sudo apt install nginx
```

Simple nginx config (`/etc/nginx/sites-available/temporal-poc`):
```nginx
server {
    listen 80;
    server_name your-domain.com;
    
    location / {
        proxy_pass http://localhost:8000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

## Environment Configuration

### Simple Environment Variables

Create `.env.prod` file:
```bash
# Database
DB_HOST=postgres
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=change_this_password
DB_NAME=orders_db

# Temporal
TEMPORAL_HOST=temporal:7233

# API
PORT=8000
LOG_LEVEL=info
```

### Basic Security

```bash
# 1. Change default passwords
# 2. Use environment variables for secrets
# 3. Enable firewall
sudo ufw allow 22
sudo ufw allow 80
sudo ufw allow 443
sudo ufw enable

# 4. Set up SSL with Let's Encrypt (if using custom domain)
sudo certbot --nginx -d your-domain.com
```

## Monitoring and Maintenance

### Simple Health Monitoring

Create a simple monitoring script (`monitor.sh`):
```bash
#!/bin/bash

# Check if API is responding
if curl -f http://localhost:8000/health > /dev/null 2>&1; then
    echo "✅ API is healthy"
else
    echo "❌ API is down - restarting..."
    docker-compose restart api-service
fi

# Check if containers are running
if [ $(docker-compose ps -q | wc -l) -lt 5 ]; then
    echo "❌ Some containers are down - restarting all..."
    docker-compose up -d
fi
```

Set up cron job:
```bash
# Run health check every 5 minutes
crontab -e
# Add: */5 * * * * /opt/temporal-poc/monitor.sh >> /var/log/temporal-monitor.log
```

### Simple Backup

Create backup script (`backup.sh`):
```bash
#!/bin/bash

# Backup database
docker exec temporal-poc_postgres_1 pg_dump -U postgres orders_db > backup_$(date +%Y%m%d).sql

# Keep only last 7 backups
ls -t backup_*.sql | tail -n +8 | xargs rm -f

# Optional: Upload to cloud storage
# aws s3 cp backup_$(date +%Y%m%d).sql s3://your-backup-bucket/
```

Daily backup cron:
```bash
# Backup daily at 2 AM
0 2 * * * /opt/temporal-poc/backup.sh
```

### View Logs

```bash
# View all logs
docker-compose logs -f

# View specific service logs
docker-compose logs -f api-service
docker-compose logs -f worker

# Check system resources
docker stats
```

## Scaling Up (When You Need It)

### Add More Workers
```yaml
# In docker-compose.prod.yml, just increase replicas:
worker:
  deploy:
    replicas: 3  # Instead of 1
```

### Add Load Balancer
```yaml
# Add nginx load balancer
nginx:
  image: nginx:alpine
  ports:
    - "80:80"
  volumes:
    - ./nginx.conf:/etc/nginx/nginx.conf
  depends_on:
    - api-service
```

Simple `nginx.conf`:
```nginx
events {}
http {
    upstream api {
        server api-service-1:8000;
        server api-service-2:8000;
    }
    
    server {
        listen 80;
        location / {
            proxy_pass http://api;
        }
    }
}
```

## Troubleshooting

### Common Issues

**Services won't start:**
```bash
# Check logs
docker-compose logs

# Check if ports are available
netstat -tulpn | grep :8000
```

**Database connection issues:**
```bash
# Check if PostgreSQL is running
docker-compose ps postgres

# Test connection
docker exec -it temporal-poc_postgres_1 psql -U postgres -d orders_db
```

**Out of disk space:**
```bash
# Clean up Docker
docker system prune -a

# Check disk usage
df -h
du -sh /var/lib/docker/
```

**Performance issues:**
```bash
# Check resource usage
docker stats

# Check system load
top
htop
```

This simple approach gets you from development to production without overcomplicating things. You can always add more sophisticated deployment strategies later when you actually need them!