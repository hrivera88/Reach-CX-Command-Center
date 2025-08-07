## Phase 3: Automation & Intelligence

### `phase3-automation-context.md`

```markdown
# CX Command Center - Phase 3: Automation & Intelligence

## Overview
The final phase adds intelligent automation, real-time notifications, and predictive capabilities to transform the platform from reactive to proactive.

## New Components
- **Apache Airflow**: Workflow orchestration
- **Redis Pub/Sub**: Real-time event streaming
- **WebSocket**: Live updates to frontend
- **ML Models**: Churn prediction, next best action
- **Notification Engine**: Multi-channel alerts

## Architecture Enhancements

### Event-Driven Architecture
External APIs → Event Ingestion → Kafka/Redis Streams → Processing → Actions
↓
Rule Engine → Automated Workflows
↓
Notifications → Slack/Email/In-App
## Automation Workflows

### 1. Health Score Alerts
```python
# airflow/dags/health_monitoring_dag.py
from airflow import DAG
from airflow.operators.python import PythonOperator
from datetime import datetime, timedelta

def check_health_scores(**context):
    """Check for customers whose health dropped significantly"""
    ch_client = clickhouse_driver.Client('clickhouse')
    
    query = """
    SELECT 
        customer_id,
        health_score as current_score,
        lagInFrame(health_score, 1) OVER (
            PARTITION BY customer_id 
            ORDER BY timestamp
        ) as previous_score
    FROM customer_health_history
    WHERE timestamp > now() - INTERVAL 1 DAY
    """
    
    results = ch_client.execute(query)
    
    alerts = []
    for customer_id, current, previous in results:
        if previous and current < previous - 10:
            alerts.append({
                'customer_id': customer_id,
                'current_score': current,
                'drop': previous - current,
                'severity': 'high' if current < 40 else 'medium'
            })
    
    return alerts

def trigger_playbooks(**context):
    """Execute automated playbooks based on alerts"""
    alerts = context['task_instance'].xcom_pull(task_ids='check_health')
    
    for alert in alerts:
        if alert['severity'] == 'high':
            # Trigger immediate CSM notification
            send_urgent_notification(alert)
            # Schedule executive check-in
            create_task(alert['customer_id'], 'executive_checkin')
        else:
            # Standard re-engagement playbook
            execute_playbook('re_engagement', alert['customer_id'])

def send_urgent_notification(alert):
   """Send multi-channel notifications"""
   # Slack notification
   slack_client.chat_postMessage(
       channel='#customer-alerts',
       text=f"🚨 Health Score Alert: Customer {alert['customer_id']} dropped {alert['drop']} points to {alert['current_score']}"
   )
   
   # Email to assigned CSM
   csm_email = get_csm_email(alert['customer_id'])
   send_email(
       to=csm_email,
       subject=f"Urgent: Customer Health Alert",
       template='health_alert',
       context=alert
   )
   
   # In-app notification via WebSocket
   redis_client.publish(f"csm:{alert['customer_id']}", json.dumps(alert))

# DAG Definition
default_args = {
   'owner': 'cx-team',
   'depends_on_past': False,
   'email_on_failure': True,
   'retries': 1,
   'retry_delay': timedelta(minutes=5)
}

dag = DAG(
   'health_monitoring',
   default_args=default_args,
   description='Monitor customer health and trigger alerts',
   schedule_interval='*/30 * * * *',  # Every 30 minutes
   start_date=datetime(2024, 1, 1),
   catchup=False
)

check_task = PythonOperator(
   task_id='check_health',
   python_callable=check_health_scores,
   dag=dag
)

playbook_task = PythonOperator(
   task_id='trigger_playbooks',
   python_callable=trigger_playbooks,
   dag=dag
)

check_task >> playbook_task
```
### 2. Churn Prediction Model
```python
# ml/churn_predictor.py
import pandas as pd
import numpy as np
from sklearn.ensemble import RandomForestClassifier
from sklearn.model_selection import train_test_split
import joblib
import clickhouse_driver

class ChurnPredictor:
    def __init__(self):
        self.model = None
        self.ch_client = clickhouse_driver.Client('clickhouse')
        
    def train_model(self):
        """Train churn prediction model on historical data"""
        # Fetch training data
        query = """
        SELECT 
            customer_id,
            avg(health_score) as avg_health,
            min(health_score) as min_health,
            stddevPop(health_score) as health_volatility,
            sum(support_tickets) as total_tickets,
            avg(active_users) as avg_users,
            max(last_login_days) as max_days_inactive,
            avg(feature_adoption) as avg_adoption,
            max(mrr) as max_mrr,
            min(mrr) as min_mrr,
            -- Label: 1 if churned (mrr = 0 in future)
            max(CASE WHEN mrr = 0 THEN 1 ELSE 0 END) as churned
        FROM customer_health_history
        WHERE timestamp > now() - INTERVAL 180 DAY
        GROUP BY customer_id
        HAVING count(*) > 30  -- At least 30 days of history
        """
        
        df = pd.DataFrame(self.ch_client.execute(query))
        
        # Feature engineering
        df['mrr_volatility'] = df['max_mrr'] - df['min_mrr']
        df['engagement_score'] = df['avg_users'] * df['avg_adoption']
        
        # Prepare for training
        features = ['avg_health', 'min_health', 'health_volatility', 
                   'total_tickets', 'avg_users', 'max_days_inactive',
                   'avg_adoption', 'mrr_volatility', 'engagement_score']
        
        X = df[features]
        y = df['churned']
        
        # Train model
        X_train, X_test, y_train, y_test = train_test_split(X, y, test_size=0.2)
        
        self.model = RandomForestClassifier(
            n_estimators=100,
            max_depth=10,
            random_state=42
        )
        self.model.fit(X_train, y_train)
        
        # Save model
        joblib.dump(self.model, 'models/churn_predictor.pkl')
        
        # Log performance
        accuracy = self.model.score(X_test, y_test)
        print(f"Model accuracy: {accuracy:.2f}")
        
    def predict_churn_risk(self, customer_id):
        """Predict churn probability for a customer"""
        # Load model if not loaded
        if not self.model:
            self.model = joblib.load('models/churn_predictor.pkl')
            
        # Get customer features
        features = self._get_customer_features(customer_id)
        
        # Predict
        churn_probability = self.model.predict_proba([features])[0][1]
        
        return {
            'customer_id': customer_id,
            'churn_probability': churn_probability,
            'risk_level': self._get_risk_level(churn_probability),
            'top_risk_factors': self._get_risk_factors(features)
        }
```
### 3. Automated Playbooks
```yaml
# playbooks/re_engagement.yaml
name: Customer Re-engagement
trigger:
  - health_score_drop: 10
  - days_inactive: 14
  - support_tickets: 5

actions:
  - send_email:
      template: check_in
      to: customer_primary_contact
      cc: assigned_csm
      
  - schedule_call:
      type: check_in
      duration: 30
      within_days: 3
      
  - create_task:
      title: "Review customer usage patterns"
      assigned_to: csm
      due_days: 2
      
  - enable_feature:
      feature: premium_support
      duration_days: 30
      
  - send_slack:
      channel: customer_success
      message: "Re-engagement playbook triggered for {customer_name}"

success_criteria:
  - health_score_increase: 5
  - login_within_days: 7
  - positive_interaction: true

escalation:
  if_no_response_days: 5
  actions:
    - notify_manager
    - schedule_executive_call
```
### 4. Real-time Event Processing
```go
// internal/events/processor.go
package events

import (
    "context"
    "encoding/json"
    "github.com/go-redis/redis/v8"
    "github.com/gorilla/websocket"
)

type EventProcessor struct {
    redis     *redis.Client
    clients   map[string]*websocket.Conn
    rules     []AutomationRule
}

type Event struct {
    Type       string                 `json:"type"`
    CustomerID string                 `json:"customer_id"`
    Data       map[string]interface{} `json:"data"`
    Timestamp  time.Time             `json:"timestamp"`
}

type AutomationRule struct {
    Name       string
    Condition  func(Event) bool
    Action     func(Event) error
}

func (ep *EventProcessor) Start(ctx context.Context) {
    // Subscribe to event streams
    pubsub := ep.redis.Subscribe(ctx, "events:*")
    defer pubsub.Close()
    
    ch := pubsub.Channel()
    
    for msg := range ch {
        var event Event
        if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
            continue
        }
        
        // Process through rules engine
        ep.processEvent(event)
        
        // Send to WebSocket clients
        ep.broadcastToClients(event)
    }
}

func (ep *EventProcessor) processEvent(event Event) {
    for _, rule := range ep.rules {
        if rule.Condition(event) {
            go rule.Action(event)
        }
    }
}

// Example rules
func (ep *EventProcessor) setupRules() {
    // Rule: Urgent support ticket
    ep.rules = append(ep.rules, AutomationRule{
        Name: "urgent_support_ticket",
        Condition: func(e Event) bool {
            return e.Type == "support_ticket" && 
                   e.Data["priority"] == "urgent"
        },
        Action: func(e Event) error {
            // Notify CSM immediately
            return ep.notifyCSM(e.CustomerID, "Urgent support ticket created")
        },
    })
    
    // Rule: Multiple failed logins
    ep.rules = append(ep.rules, AutomationRule{
        Name: "failed_login_alert",
        Condition: func(e Event) bool {
            return e.Type == "login_failed" && 
                   e.Data["attempt_count"].(int) > 3
        },
        Action: func(e Event) error {
            // Reach out proactively
            return ep.sendPasswordResetEmail(e.CustomerID)
        },
    })
}
```
### 5. Intelligent Recommendations
```python
# ml/next_best_action.py
import pandas as pd
from sklearn.preprocessing import StandardScaler
from sklearn.cluster import KMeans
import numpy as np

class NextBestActionEngine:
    def __init__(self):
        self.action_history = self._load_action_history()
        self.customer_segments = self._create_segments()
        
    def recommend_action(self, customer_id):
        """Recommend the next best action for a customer"""
        # Get customer profile
        profile = self._get_customer_profile(customer_id)
        segment = self._get_customer_segment(profile)
        
        # Get successful actions for similar customers
        similar_customers = self._find_similar_customers(customer_id, segment)
        successful_actions = self._get_successful_actions(similar_customers)
        
        # Rank actions by success rate and recency
        recommendations = []
        for action, stats in successful_actions.items():
            score = stats['success_rate'] * stats['recency_weight']
            recommendations.append({
                'action': action,
                'score': score,
                'expected_impact': stats['avg_health_improvement'],
                'confidence': stats['sample_size'] / 100  # Normalize
            })
        
        # Sort by score and return top 3
        recommendations.sort(key=lambda x: x['score'], reverse=True)
        return recommendations[:3]
    
    def _get_successful_actions(self, customer_ids):
        """Analyze which actions led to positive outcomes"""
        query = """
        SELECT 
            action_type,
            COUNT(*) as count,
            AVG(health_score_change) as avg_improvement,
            AVG(CASE WHEN outcome = 'success' THEN 1 ELSE 0 END) as success_rate
        FROM customer_actions
        WHERE customer_id IN :customer_ids
        AND created_at > now() - INTERVAL 90 DAY
        GROUP BY action_type
        HAVING success_rate > 0.6
        """
        # Execute and return results
```
### WebSocket Implementation
```go
// internal/websocket/hub.go
package websocket

type Hub struct {
    clients    map[string]map[*Client]bool
    broadcast  chan Message
    register   chan *Client
    unregister chan *Client
}

type Client struct {
    hub        *Hub
    conn       *websocket.Conn
    send       chan []byte
    customerID string
    userID     string
}

type Message struct {
    Type       string      `json:"type"`
    CustomerID string      `json:"customer_id"`
    Data       interface{} `json:"data"`
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.clients[client.customerID][client] = true
            
        case client := <-h.unregister:
            if _, ok := h.clients[client.customerID][client]; ok {
                delete(h.clients[client.customerID], client)
                close(client.send)
            }
            
        case message := <-h.broadcast:
            // Send to all clients watching this customer
            for client := range h.clients[message.CustomerID] {
                select {
                case client.send <- message:
                default:
                    close(client.send)
                    delete(h.clients[message.CustomerID], client)
                }
            }
        }
    }
}
```
### Frontend Real-time Updates
```typescript
// hooks/useRealtimeUpdates.ts
import { useEffect, useState } from 'react';

export function useRealtimeUpdates(customerId: string) {
    const [socket, setSocket] = useState<WebSocket | null>(null);
    const [alerts, setAlerts] = useState<Alert[]>([]);
    
    useEffect(() => {
        const ws = new WebSocket(`ws://localhost:8080/ws?customer=${customerId}`);
        
        ws.onmessage = (event) => {
            const message = JSON.parse(event.data);
            
            switch (message.type) {
                case 'health_alert':
                    showNotification({
                        title: 'Health Score Alert',
                        message: `Customer health dropped to ${message.data.score}`,
                        type: 'warning'
                    });
                    break;
                    
                case 'churn_risk':
                    showNotification({
                        title: 'Churn Risk Detected',
                        message: `${message.data.probability}% churn risk`,
                        type: 'error'
                    });
                    break;
                    
                case 'playbook_triggered':
                    showNotification({
                        title: 'Automation Triggered',
                        message: `${message.data.playbook} playbook started`,
                        type: 'info'
                    });
                    break;
            }
            
            setAlerts(prev => [...prev, message]);
        };
        
        setSocket(ws);
        
        return () => ws.close();
    }, [customerId]);
    
    return { alerts, socket };
}
```
### Complete Docker Compose
```yaml
version: '3.8'

services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_DB: cxcommand
      POSTGRES_USER: admin
      POSTGRES_PASSWORD: secret
    volumes:
      - postgres_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"
    networks:
      - cx-network

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    networks:
      - cx-network

  clickhouse:
    image: clickhouse/clickhouse-server:latest
    ports:
      - "8123:8123"
      - "9000:9000"
    volumes:
      - clickhouse_data:/var/lib/clickhouse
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
    networks:
      - cx-network

  airflow:
    image: apache/airflow:2.7.0
    environment:
      AIRFLOW__CORE__EXECUTOR: LocalExecutor
      AIRFLOW__DATABASE__SQL_ALCHEMY_CONN: postgresql+psycopg2://admin:secret@postgres/airflow
      AIRFLOW__CORE__LOAD_EXAMPLES: 'false'
    volumes:
      - ./airflow/dags:/opt/airflow/dags
      - ./airflow/plugins:/opt/airflow/plugins
    ports:
      - "8090:8080"
    networks:
      - cx-network

  # Mock Services
  mock-salesforce:
    build: ./mock-services/salesforce
    ports:
      - "3001:3001"
    networks:
      - cx-network

  mock-zendesk:
    build: ./mock-services/zendesk
    ports:
      - "3002:3002"
    networks:
      - cx-network

  mock-analytics:
    build: ./mock-services/analytics
    ports:
      - "3003:3003"
    networks:
      - cx-network

  # Application Services
  backend:
    build: ./backend
    ports:
      - "8080:8080"
    environment:
      DATABASE_URL: postgres://admin:secret@postgres:5432/cxcommand?sslmode=disable
      REDIS_URL: redis://redis:6379
      CLICKHOUSE_URL: clickhouse://clickhouse:9000
    depends_on:
      - postgres
      - redis
      - clickhouse
    networks:
      - cx-network

  frontend:
    build: ./frontend
    ports:
      - "3000:3000"
    environment:
      REACT_APP_API_URL: http://localhost:8080
      REACT_APP_WS_URL: ws://localhost:8080/ws
    networks:
      - cx-network

  scheduler:
    build: ./scheduler
    depends_on:
      - postgres
      - clickhouse
      - redis
    environment:
      DATABASE_URL: postgres://admin:secret@postgres:5432/cxcommand
      CLICKHOUSE_HOST: clickhouse
      REDIS_URL: redis://redis:6379
    networks:
      - cx-network

networks:
  cx-network:
    driver: bridge

volumes:
  postgres_data:
  clickhouse_data:
```
### Success Criteria - Phase 3
 Automated playbooks trigger based on conditions
 Real-time notifications work across channels
 Churn prediction achieves >80% accuracy
 WebSocket delivers updates in <100ms
 Next best action recommendations are relevant
 CSMs report 50% reduction in manual tasks
 Airflow DAGs run reliably
 System handles 100+ concurrent users