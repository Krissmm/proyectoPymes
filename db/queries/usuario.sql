-- name: GetUserByEmail :one
SELECT 
    u.id_usuario,
    u.nombre,
    u.apellidos,
    u.email,
    u.contrasena,
    u.created_at,
    u.updated_at,
    u.remember_token,
    COALESCE(GROUP_CONCAT(DISTINCT r.nombre SEPARATOR ','), '') as roles
FROM usuario u
LEFT JOIN usuariorol ur ON ur.id_usuario = u.id_usuario
LEFT JOIN rol r ON r.id_rol = ur.id_rol
WHERE u.email = ?
GROUP BY u.id_usuario;

--  CRUD

-- name: CreateUser :exec
INSERT INTO usuario (nombre, apellidos, email, contrasena)
VALUES (?, ?, ?, ?);

-- name: GetUsers :many
SELECT id_usuario, nombre, apellidos, email, created_at, updated_at
FROM usuario
ORDER BY created_at DESC;

-- name: GetUserByID :one
SELECT id_usuario, nombre, apellidos, email, created_at, updated_at
FROM usuario
WHERE id_usuario = ?;

-- name: UpdateUser :exec
UPDATE usuario
SET nombre = ?, apellidos = ?, email = ?
WHERE id_usuario = ?;

-- name: DeleteUser :exec
DELETE FROM usuario
WHERE id_usuario = ?;
