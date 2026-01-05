-- Create users table
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(100) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert sample user
-- Username: admin, Password: admin123
INSERT INTO users (username, password, email) 
VALUES ('admin', 'admin123', 'admin@example.com')
ON CONFLICT (username) DO NOTHING;

-- Insert more sample users
INSERT INTO users (username, password, email) 
VALUES 
    ('user1', 'password123', 'user1@example.com'),
    ('user2', 'password456', 'user2@example.com')
ON CONFLICT (username) DO NOTHING;
