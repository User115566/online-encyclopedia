SET client_encoding = 'UTF8';

DROP TABLE IF EXISTS article_links, article_versions, articles, categories, users, roles CASCADE;

CREATE TABLE roles (
    role_id SERIAL PRIMARY KEY,
    role_name VARCHAR(50) NOT NULL UNIQUE
);

CREATE TABLE users (
    user_id SERIAL PRIMARY KEY,
    username VARCHAR(100) NOT NULL UNIQUE,
    email VARCHAR(150) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    role_id INT NOT NULL REFERENCES roles(role_id) ON DELETE RESTRICT
);

CREATE TABLE categories (
    category_id SERIAL PRIMARY KEY,
    name VARCHAR(150) NOT NULL,
    parent_id INT REFERENCES categories(category_id) ON DELETE SET NULL
);

CREATE TABLE articles (
    article_id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'draft',
    category_id INT NOT NULL REFERENCES categories(category_id) ON DELETE RESTRICT,
    author_id INT NOT NULL REFERENCES users(user_id) ON DELETE RESTRICT,
    archive_reason TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE article_versions (
    version_id SERIAL PRIMARY KEY,
    article_id INT NOT NULL REFERENCES articles(article_id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    content TEXT NOT NULL,
    edited_by INT NOT NULL REFERENCES users(user_id) ON DELETE RESTRICT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE article_links (
    source_article_id INT NOT NULL REFERENCES articles(article_id) ON DELETE CASCADE,
    target_article_id INT NOT NULL REFERENCES articles(article_id) ON DELETE CASCADE,
    PRIMARY KEY (source_article_id, target_article_id)
);

INSERT INTO roles (role_name) VALUES ('admin'), ('editor'), ('author'), ('reader');
INSERT INTO users (username, email, password_hash, role_id) VALUES ('admin_user', 'admin@encyc.ru', 'hash123', 1);
INSERT INTO categories (name) VALUES ('IT and Programming'), ('Natural Sciences');
INSERT INTO articles (title, content, status, category_id, author_id)
VALUES 
    ('Go Programming Language', 'Compiled language by Google.', 'published', 1, 1),
    ('REST API', 'Architectural style for web services.', 'pending_review', 1, 1);
INSERT INTO article_versions (article_id, title, content, edited_by)
VALUES (1, 'Go Language Draft', 'Initial draft text.', 1);