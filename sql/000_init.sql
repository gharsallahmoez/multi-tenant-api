CREATE TABLE IF NOT EXISTS tenants (
        id TEXT PRIMARY KEY
);

CREATE TABLE IF NOT EXISTS users (
        id       TEXT PRIMARY KEY,
        email    TEXT UNIQUE NOT NULL,
        password TEXT NOT NULL,
        tenant_id TEXT NOT NULL,
        role     TEXT NOT NULL,
        FOREIGN KEY (tenant_id) REFERENCES tenants(id)
    );

CREATE TABLE IF NOT EXISTS projects (
        id         TEXT PRIMARY KEY,
        name       TEXT NOT NULL,
        tenant_id  TEXT NOT NULL,
        created_at DATETIME NOT NULL,
        FOREIGN KEY (tenant_id) REFERENCES tenants(id)
    );
