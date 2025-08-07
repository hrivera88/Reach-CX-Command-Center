CREATE TABLE customers (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    company VARCHAR(255),
    health_score DECIMAL(5,2) DEFAULT 100.00,
    status VARCHAR(50) DEFAULT 'active',
    salesforce_id VARCHAR(100),
    zendesk_id VARCHAR(100),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_customers_email ON customers(email);
CREATE INDEX idx_customers_health_score ON customers(health_score);
CREATE INDEX idx_customers_status ON customers(status);
CREATE INDEX idx_customers_company ON customers(company);
CREATE INDEX idx_customers_salesforce_id ON customers(salesforce_id);
CREATE INDEX idx_customers_zendesk_id ON customers(zendesk_id);