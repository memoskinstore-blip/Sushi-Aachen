# Production Deployment Spec

**Spec ID**: deployment  
**Change ID**: performance-security-deploy  
**Status**: ADDED  
**Version**: 1.0

---

## ADDED Requirements

### DEPL-001: Production Environment

**Description**: Production environment must be properly configured with required services.

**Acceptance Criteria**:
- Cloud server provisioned (AWS/GCP/DigitalOcean)
- MySQL 8.0+ configured for production
- Redis for caching configured
- Domain DNS pointing to production server
- SSL certificate installed and valid

**Priority**: P0

**Infrastructure Requirements**:
```
Minimum Production Spec:
- CPU: 2 vCPU
- Memory: 4GB RAM
- Storage: 50GB SSD
- Database: Managed MySQL or self-hosted
- Cache: Redis 6+
```

#### Scenario: Production Services Available
**Given** the production environment is set up
**When** checking service status
**Then** all services (MySQL, Redis, Backend, Frontend) should be running

#### Scenario: SSL Certificate Valid
**Given** HTTPS is configured
**When** checking the certificate
**Then** the certificate should be valid and not expired

---

### DEPL-002: Docker Configuration

**Description**: Application must run in Docker containers for consistent deployment.

**Acceptance Criteria**:
- Frontend Dockerfile (multi-stage build)
- Backend Dockerfile
- docker-compose.prod.yml for orchestration
- Health checks configured
- Images built successfully

**Priority**: P0

**Frontend Dockerfile**:
```dockerfile
# Build stage
FROM node:20-alpine AS builder
WORKDIR /app
COPY package*.json ./
RUN npm ci
COPY . .
RUN npm run build

# Production stage
FROM nginx:alpine
COPY --from=builder /app/dist /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf
EXPOSE 3000
CMD ["nginx", "-g", "daemon off;"]
```

**Backend Dockerfile**:
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server cmd/main.go

FROM alpine:latest
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser
COPY --from=builder /app/server /app/
EXPOSE 8080
CMD ["/app/server"]
```

#### Scenario: Docker Images Build Successfully
**Given** Dockerfiles are defined
**When** running docker build
**Then** both frontend and backend images should build without errors

#### Scenario: Containers Start With Health Checks
**Given** docker-compose is executed
**When** containers are started
**Then** health checks should pass for all services

---

### DEPL-003: CI/CD Pipeline

**Description**: Automated CI/CD pipeline must be configured for deployments.

**Acceptance Criteria**:
- GitHub Actions workflow for testing
- Automatic build on main branch
- Automatic deployment on tag push
- Manual approval for production deployment

**Pipeline Stages**:
```
1. Test (on every PR)
   ├── Lint frontend
   ├── Type check frontend
   ├── Build frontend
   └── Run backend tests

2. Build (on main branch)
   ├── Build Docker images
   ├── Push to registry

3. Deploy (on tag v*)
   ├── Deploy to staging
   ├── Health check
   └── Deploy to production
```

**Priority**: P0

#### Scenario: CI Pipeline Passes
**Given** a pull request is opened
**When** CI pipeline runs
**Then** all tests and builds must pass before merge

#### Scenario: CD Pipeline Deploys
**Given** a version tag is pushed
**When** CD pipeline runs
**Then** the application should be deployed to production

---

### DEPL-004: Monitoring

**Description**: Production must have monitoring and alerting configured.

**Acceptance Criteria**:
- Error rate monitoring (alerts if > 1%)
- Response time monitoring (alerts if P95 > 1s)
- Uptime monitoring (alerts if down > 5 min)
- Dashboard for real-time visibility

**Priority**: P1

**Monitoring Stack**:
- Prometheus for metrics collection
- Grafana for dashboards
- Alertmanager for alerting
- PagerDuty or Slack for notifications

**Alert Rules**:
```yaml
groups:
  - name: sushi-alerts
    rules:
      - alert: HighErrorRate
        expr: rate(http_requests_total{status=~"5.."}[5m]) / rate(http_requests_total[5m]) > 0.01
        for: 5m
        labels:
          severity: critical
        annotations:
          summary: High error rate detected

      - alert: HighResponseTime
        expr: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m])) > 1
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: High response time detected
```

#### Scenario: Error Rate Alert Triggered
**Given** the application experiences high errors
**When** error rate exceeds 1%
**Then** an alert should be sent to the team

#### Scenario: Dashboard Shows Metrics
**Given** the monitoring system is running
**When** accessing Grafana
**Then** real-time metrics should be visible

---

### DEPL-005: Backup and Recovery

**Description**: Data must be backed up with documented recovery procedures.

**Acceptance Criteria**:
- Database backups every 6 hours
- Backups retained for 30 days
- Weekly backup restore test
- Recovery time objective (RTO) < 4 hours
- Recovery point objective (RPO) < 6 hours

**Priority**: P1

**Backup Script**:
```bash
#!/bin/bash
# Daily database backup script

BACKUP_DIR="/backups"
DATE=$(date +%Y%m%d_%H%M%S)
DB_BACKUP="$BACKUP_DIR/sushi_db_$DATE.sql.gz"

# Create backup
mysqldump -u$DB_USER -p$DB_PASS $DB_NAME | gzip > $DB_BACKUP

# Upload to cloud storage
aws s3 cp $DB_BACKUP s3://sushi-backups/

# Cleanup old backups (keep 30 days)
find $BACKUP_DIR -name "sushi_db_*.sql.gz" -mtime +30 -delete
```

#### Scenario: Backup Created Successfully
**Given** the backup script runs
**When** the backup completes
**Then** a compressed SQL file should exist in the backup directory

#### Scenario: Recovery From Backup
**Given** a disaster recovery is needed
**When** restoring from backup
**Then** the database should be restored within RTO

---

### DEPL-006: Rollback Procedure

**Description**: Must have ability to rollback deployments if issues arise.

**Acceptance Criteria**:
- Previous version preserved for 7 days
- Rollback process documented
- Rollback execution time < 5 minutes
- No data loss during rollback

**Priority**: P1

**Rollback Commands**:
```bash
# Rollback Docker images
docker-compose -f docker-compose.prod.yml pull
docker-compose -f docker-compose.prod.yml up -d

# Or revert to previous tag
git checkout v1.0.0
./deploy.sh
```

#### Scenario: Rollback Executed
**Given** a deployment has issues
**When** rollback is triggered
**Then** the previous version should be running within 5 minutes

---

## Related Capabilities

- [Security](../security/spec.md): Security headers configured at deployment
- [Performance](../performance/spec.md): Performance requirements affect infrastructure sizing
