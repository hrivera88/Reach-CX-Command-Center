## Phase 2: Analytics Enhancement

### `phase2-analytics-context.md`

```markdown
# CX Command Center - Phase 2: Analytics Enhancement

## Overview
Building on Phase 1's foundation, we now add powerful analytics capabilities using ClickHouse for time-series data and Metabase for visualization.

## New Components
- **ClickHouse**: OLAP database for analytics
- **Metabase**: Self-service BI tool
- **Python ETL Scripts**: Data transformation
- **Scheduled Jobs**: Automated calculations

## Architecture Changes

### Data Flow
PostgreSQL (Operational) → Python ETL → ClickHouse (Analytics) → Metabase (Visualization)
↓
Health Score Engine
↓
Redis (Cache) → API → Frontend

## ClickHouse Schema

```sql
-- Customer health time series
CREATE TABLE customer_health_history (
    customer_id UUID,
    timestamp DateTime,
    health_score UInt8,
    mrr Decimal(10, 2),
    active_users UInt32,
    support_tickets UInt32,
    last_login_days UInt16,
    feature_adoption Decimal(5, 2),
    risk_factors Array(String)
) ENGINE = MergeTree()
PARTITION BY toYYYYMM(timestamp)
ORDER BY (customer_id, timestamp);

-- Aggregated daily metrics
CREATE TABLE daily_customer_metrics (
    date Date,
    customer_id UUID,
    logins UInt32,
    api_calls UInt32,
    data_processed UInt64,
    error_count UInt32,
    response_time_p95 Float32
) ENGINE = SummingMergeTree()
PARTITION BY toYYYYMM(date)
ORDER BY (customer_id, date);

-- Support ticket analytics
CREATE TABLE support_analytics (
    ticket_id UInt64,
    customer_id UUID,
    created_at DateTime,
    resolved_at Nullable(DateTime),
    resolution_time_minutes Nullable(UInt32),
    satisfaction_score Nullable(UInt8),
    category String,
    priority String,
    tags Array(String)
) ENGINE = MergeTree()
ORDER BY (customer_id, created_at);
```
### ETL Scripts
### Health Score Calculator

```python
# etl/calculate_health_scores.py
import pandas as pd
from datetime import datetime, timedelta
from sqlalchemy import create_engine
import clickhouse_driver
import numpy as np

class HealthScoreCalculator:
    def __init__(self):
        self.pg_engine = create_engine('postgresql://admin:secret@postgres:5432/cxcommand')
        self.ch_client = clickhouse_driver.Client('clickhouse')
        
    def calculate_health_score(self):
        # Fetch data from PostgreSQL
        query = """
        SELECT 
            c.id as customer_id,
            c.mrr,
            COUNT(DISTINCT l.user_id) as active_users,
            COUNT(DISTINCT s.id) as support_tickets,
            AVG(s.satisfaction_score) as avg_satisfaction,
            MAX(l.created_at) as last_login
        FROM customers c
        LEFT JOIN user_logins l ON c.id = l.customer_id 
            AND l.created_at > NOW() - INTERVAL '30 days'
        LEFT JOIN support_tickets s ON c.id = s.customer_id
            AND s.created_at > NOW() - INTERVAL '30 days'
        GROUP BY c.id, c.mrr
        """
        
        df = pd.read_sql(query, self.pg_engine)
        
        # Calculate components
        df['login_score'] = np.clip(100 - (datetime.now() - df['last_login']).dt.days * 3, 0, 100)
        df['support_score'] = np.clip(100 - df['support_tickets'] * 5, 0, 100)
        df['satisfaction_score'] = df['avg_satisfaction'].fillna(7) * 10
        df['usage_score'] = np.clip(df['active_users'] * 2, 0, 100)
        
        # Weighted health score
        df['health_score'] = (
            df['login_score'] * 0.25 +
            df['support_score'] * 0.25 +
            df['satisfaction_score'] * 0.30 +
            df['usage_score'] * 0.20
        ).round()
        
        # Identify risk factors
        df['risk_factors'] = df.apply(self._identify_risks, axis=1)
        
        # Insert into ClickHouse
        df['timestamp'] = datetime.now()
        self._insert_to_clickhouse(df)
        
        # Update PostgreSQL
        self._update_current_scores(df)
        
    def _identify_risks(self, row):
        risks = []
        if row['login_score'] < 30:
            risks.append('low_engagement')
        if row['support_tickets'] > 10:
            risks.append('high_support_volume')
        if row['satisfaction_score'] < 60:
            risks.append('low_satisfaction')
        if row['usage_score'] < 40:
            risks.append('low_adoption')
        return risks

```
```python
# etl/aggregate_usage.py
import pandas as pd
from datetime import datetime, timedelta
import clickhouse_driver
from sqlalchemy import create_engine

class UsageAggregator:
    def __init__(self):
        self.pg_engine = create_engine('postgresql://admin:secret@postgres:5432/cxcommand')
        self.ch_client = clickhouse_driver.Client('clickhouse')
        
    def aggregate_daily_metrics(self, date=None):
        if not date:
            date = datetime.now().date() - timedelta(days=1)
            
        # Aggregate from event logs
        query = f"""
        SELECT 
            customer_id,
            COUNT(DISTINCT user_id) as logins,
            COUNT(CASE WHEN event_type = 'api_call' THEN 1 END) as api_calls,
            SUM(data_size_bytes) as data_processed,
            COUNT(CASE WHEN error = true THEN 1 END) as error_count,
            PERCENTILE_CONT(0.95) WITHIN GROUP (ORDER BY response_time_ms) as response_time_p95
        FROM event_logs
        WHERE DATE(created_at) = '{date}'
        GROUP BY customer_id
        """
        
        df = pd.read_sql(query, self.pg_engine)
        df['date'] = date
        
        # Insert into ClickHouse
        self.ch_client.execute(
            'INSERT INTO daily_customer_metrics VALUES',
            df.to_dict('records')
        )
```
```markdown
### Metabase Dashboards
### Executive Dashboard

Total customers by health tier
MRR at risk
Churn prediction (30/60/90 day)
Support volume trends
Feature adoption rates

### CSM Dashboard

My customers health scores
Upcoming renewals
At-risk accounts requiring attention
Recent activity timeline
Engagement trends

### Customer 360 View

Health score history (line chart)
Usage patterns (heatmap)
Support ticket trends
Feature adoption funnel
Key stakeholder activity

### Scheduled Jobs (Cron)
```
```python
# scheduler/jobs.py
from apscheduler.schedulers.blocking import BlockingScheduler
from etl.calculate_health_scores import HealthScoreCalculator
from etl.aggregate_usage import UsageAggregator

scheduler = BlockingScheduler()

# Every 4 hours
@scheduler.scheduled_job('interval', hours=4)
def update_health_scores():
    calculator = HealthScoreCalculator()
    calculator.calculate_health_score()

# Daily at 2 AM
@scheduler.scheduled_job('cron', hour=2)
def aggregate_daily_metrics():
    aggregator = UsageAggregator()
    aggregator.aggregate_daily_metrics()

# Weekly on Mondays
@scheduler.scheduled_job('cron', day_of_week='mon', hour=6)
def generate_weekly_reports():
    # Generate and cache weekly executive reports
    pass

scheduler.start()
```
```python
# scheduler/jobs.py
from apscheduler.schedulers.blocking import BlockingScheduler
from etl.calculate_health_scores import HealthScoreCalculator
from etl.aggregate_usage import UsageAggregator

scheduler = BlockingScheduler()

# Every 4 hours
@scheduler.scheduled_job('interval', hours=4)
def update_health_scores():
    calculator = HealthScoreCalculator()
    calculator.calculate_health_score()

# Daily at 2 AM
@scheduler.scheduled_job('cron', hour=2)
def aggregate_daily_metrics():
    aggregator = UsageAggregator()
    aggregator.aggregate_daily_metrics()

# Weekly on Mondays
@scheduler.scheduled_job('cron', day_of_week='mon', hour=6)
def generate_weekly_reports():
    # Generate and cache weekly executive reports
    pass

scheduler.start()
```
```markdown
### API Enhancements
### New Analytics Endpoints
```
```go
// Analytics API endpoints
r.GET("/api/analytics/health-history/:customerId", getHealthHistory)
r.GET("/api/analytics/usage-trends/:customerId", getUsageTrends)
r.GET("/api/analytics/cohort-analysis", getCohortAnalysis)
r.GET("/api/analytics/churn-prediction", getChurnPrediction)
r.GET("/api/analytics/executive-summary", getExecutiveSummary)
```
```markdown
Performance Optimizations
Caching Strategy
```
```go
// Cache analytics queries in Redis
func getHealthHistory(c *gin.Context) {
    customerId := c.Param("customerId")
    cacheKey := fmt.Sprintf("health_history:%s", customerId)
    
    // Try cache first
    cached, err := redisClient.Get(ctx, cacheKey).Result()
    if err == nil {
        c.JSON(200, cached)
        return
    }
    
    // Query ClickHouse
    data := queryClickHouse(...)
    
    // Cache for 1 hour
    redisClient.Set(ctx, cacheKey, data, time.Hour)
    c.JSON(200, data)
}
```
```go
// Cache analytics queries in Redis
func getHealthHistory(c *gin.Context) {
    customerId := c.Param("customerId")
    cacheKey := fmt.Sprintf("health_history:%s", customerId)
    
    // Try cache first
    cached, err := redisClient.Get(ctx, cacheKey).Result()
    if err == nil {
        c.JSON(200, cached)
        return
    }
    
    // Query ClickHouse
    data := queryClickHouse(...)
    
    // Cache for 1 hour
    redisClient.Set(ctx, cacheKey, data, time.Hour)
    c.JSON(200, data)
}
```
```markdown
### Docker Compose Updates
```
```yaml
# Add to docker-compose.yml
  clickhouse:
    image: clickhouse/clickhouse-server:latest
    ports:
      - "8123:8123"
      - "9000:9000"
    volumes:
      - clickhouse_data:/var/lib/clickhouse
      - ./clickhouse/init.sql:/docker-entrypoint-initdb.d/init.sql
    networks:
      - cx-network

  metabase:
    image: metabase/metabase:latest
    ports:
      - "3005:3000"
    environment:
      MB_DB_TYPE: postgres
      MB_DB_DBNAME: metabase
      MB_DB_PORT: 5432
      MB_DB_USER: admin
      MB_DB_PASS: secret
      MB_DB_HOST: postgres
    depends_on:
      - postgres
    networks:
      - cx-network

  scheduler:
    build: ./scheduler
    depends_on:
      - postgres
      - clickhouse
    environment:
      DATABASE_URL: postgres://admin:secret@postgres:5432/cxcommand
      CLICKHOUSE_HOST: clickhouse
    networks:
      - cx-network
```
```markdown
### Success Criteria

 ClickHouse stores 90 days of historical data
 Health scores update automatically every 4 hours
 Metabase dashboards load in <3 seconds
 Analytics API endpoints use caching effectively
 CSMs can see trends and patterns in customer behavior
 Executives have real-time visibility into key metrics
```
