-- name: CreateChatSession :one
INSERT INTO chat_sessions (user_id, title)
VALUES ($1, $2)
RETURNING id, user_id, title, created_at, updated_at;

-- name: ListChatSessions :many
SELECT id, user_id, title, created_at, updated_at
FROM chat_sessions
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: GetChatSession :one
SELECT id, user_id, title, created_at, updated_at
FROM chat_sessions
WHERE id = $1 AND user_id = $2;

-- name: CreateChatMessage :one
INSERT INTO chat_messages (
  session_id,
  role,
  content,
  tool_name,
  metadata_json
)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, session_id, role, content, tool_name, metadata_json, created_at;

-- name: ListChatMessages :many
SELECT id, session_id, role, content, tool_name, metadata_json, created_at
FROM chat_messages
WHERE session_id = $1
ORDER BY created_at ASC;

-- name: DeleteChatSession :exec
DELETE FROM chat_sessions
WHERE id = $1 AND user_id = $2;

-- name: UpdateChatSessionTitle :exec
UPDATE chat_sessions
SET title = $3,
    updated_at = now()
WHERE id = $1 AND user_id = $2;