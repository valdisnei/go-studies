-- name: ListTasks :many
SELECT id, title, done FROM tasks ORDER BY id;

-- name: GetTask :one
SELECT id, title, done FROM tasks WHERE id = $1;

-- name: CreateTask :one
INSERT INTO tasks (title) VALUES ($1) RETURNING id, title, done;

-- name: UpdateTask :one
UPDATE tasks SET title = $2, done = $3 WHERE id = $1 RETURNING id, title, done;

-- name: DeleteTask :execrows
DELETE FROM tasks WHERE id = $1;