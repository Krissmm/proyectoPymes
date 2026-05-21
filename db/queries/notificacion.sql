-- name: CrearNotificacion :execresult
INSERT INTO notificacion (
    id_usuario,
    titulo,
    mensaje,
    id_publicacion,
    tipo
) VALUES (?,?,?,?,?);

-- name: GetNotificacionById :one
SELECT * FROM notificacion
WHERE id_notificacion = ?
LIMIT 1;

-- name: GetNotificacionByUsuario :many
SELECT * FROM notificacion
WHERE id_usuario =?
ORDER BY fecha DESC;

-- name: MarcarNotificacion :exec
UPDATE notificacion
SET leido = 1
WHERE id_notificacion=?;

-- name: DeleteNotificacion :exec
DELETE FROM notificacion
WHERE id_notificacion =?;