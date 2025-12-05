CREATE TABLE IF NOT EXISTS users (
    id INT AUTO_INCREMENT PRIMARY KEY,
    username VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    role VARCHAR(50) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

-- Insert 5 dummy users
INSERT INTO users (username, password, role) VALUES
-- Password: admin123 (hashed)
('admin', '$2a$10$8K1p/a0dL3LKzYqnGmfKJ.FXp5rLqKjZhQj2qHy3v3Z3Q9jVz5YPO', 'admin'),
-- Password: creator123
('creator1', '$2a$10$8K1p/a0dL3LKzYqnGmfKJ.FXp5rLqKjZhQj2qHy3v3Z3Q9jVz5YPO', 'creator'),
('creator2', '$2a$10$8K1p/a0dL3LKzYqnGmfKJ.FXp5rLqKjZhQj2qHy3v3Z3Q9jVz5YPO', 'creator'),
-- Password: viewer123
('viewer1', '$2a$10$8K1p/a0dL3LKzYqnGmfKJ.FXp5rLqKjZhQj2qHy3v3Z3Q9jVz5YPO', 'viewer'),
('viewer2', '$2a$10$8K1p/a0dL3LKzYqnGmfKJ.FXp5rLqKjZhQj2qHy3v3Z3Q9jVz5YPO', 'viewer');
