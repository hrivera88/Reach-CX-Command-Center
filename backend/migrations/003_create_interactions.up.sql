CREATE TABLE interactions (
    id SERIAL PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
    type VARCHAR(50) NOT NULL, -- 'support', 'sales', 'feedback', 'call', 'email'
    channel VARCHAR(50) NOT NULL, -- 'zendesk', 'salesforce', 'phone', 'email', 'chat'
    subject VARCHAR(500),
    description TEXT,
    status VARCHAR(50) DEFAULT 'open', -- 'open', 'in_progress', 'resolved', 'closed'
    priority VARCHAR(20) DEFAULT 'medium', -- 'low', 'medium', 'high', 'urgent'
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    resolved_at TIMESTAMP NULL
);

CREATE INDEX idx_interactions_customer_id ON interactions(customer_id);
CREATE INDEX idx_interactions_type ON interactions(type);
CREATE INDEX idx_interactions_channel ON interactions(channel);
CREATE INDEX idx_interactions_status ON interactions(status);
CREATE INDEX idx_interactions_priority ON interactions(priority);
CREATE INDEX idx_interactions_created_at ON interactions(created_at);
CREATE INDEX idx_interactions_resolved_at ON interactions(resolved_at);