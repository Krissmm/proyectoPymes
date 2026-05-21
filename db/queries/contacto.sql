-- name: GetContactoByUsuario :one
SELECT id_contacto
FROM contacto
WHERE id_usuario = ?;
