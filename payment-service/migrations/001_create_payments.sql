CREATE TABLE IF NOT EXISTS payments (
    id SERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL,
    amount BIGINT NOT NULL,        
    customer_email VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL,   
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
