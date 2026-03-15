-- USERS TABLE

CREATE TABLE users (
                       id SERIAL PRIMARY KEY,
                       name TEXT NOT NULL,
                       email TEXT UNIQUE NOT NULL,
                       gender TEXT,
                       birth_date DATE
);


-- FRIENDS TABLE (many-to-many relationship)

CREATE TABLE user_friends (
                              user_id INT REFERENCES users(id) ON DELETE CASCADE,
                              friend_id INT REFERENCES users(id) ON DELETE CASCADE,
                              PRIMARY KEY (user_id, friend_id),
                              CHECK (user_id <> friend_id)
);