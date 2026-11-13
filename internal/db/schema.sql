CREATE TABLE IF NOT EXISTS metadata (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    data_version INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS groups (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    collapsed INTEGER NOT NULL,
    position INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS tasks (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    group_id TEXT NOT NULL REFERENCES groups(id),
    status TEXT NOT NULL,
    done INTEGER NOT NULL,
    toggled_at TEXT,
    created_at TEXT NOT NULL,
    collapsed INTEGER NOT NULL,
    due_date TEXT,
    remind_at TEXT,
    position INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS tasks_group_status ON tasks(group_id, status);
CREATE TABLE IF NOT EXISTS subtasks (
    id TEXT PRIMARY KEY,
    task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    title TEXT NOT NULL,
    done INTEGER NOT NULL,
    position INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS subtasks_task ON subtasks(task_id);
CREATE TABLE IF NOT EXISTS settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS user_cache (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    email TEXT NOT NULL UNIQUE,
    is_premium INTEGER NOT NULL,
    trial_end_at TEXT NOT NULL,
    paid_at TEXT,
    last_sync_at TEXT NOT NULL,
    server_time TEXT NOT NULL,
    mac TEXT NOT NULL
);
