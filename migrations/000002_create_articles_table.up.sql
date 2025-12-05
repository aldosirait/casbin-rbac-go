CREATE TABLE IF NOT EXISTS articles (
    id INT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    author_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (author_id) REFERENCES users(id) ON DELETE CASCADE
);

-- Insert dummy articles
INSERT INTO articles (title, content, author_id) VALUES
('First Article by Creator1', 'Content of first article', 2),
('Second Article by Creator1', 'Content of second article', 2),
('Article by Creator2', 'Content by creator2', 3),
('Admin Article', 'Article created by admin', 1);