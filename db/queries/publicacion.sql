-- name: CreatePublicacion :exec
INSERT INTO publicacion 
(id_contacto, id_categoria, id_usuario, estado, titulo, descripcion)
VALUES (?, ?, ?, 'pendiente', ?, ?);

-- name: GetPublicaciones :many
SELECT id_publicacion, titulo, descripcion, estado 
FROM publicacion
ORDER BY fecha_creacion DESC;

-- name: UpdatePublicacion :exec
UPDATE publicacion
SET titulo = ?, descripcion = ?
WHERE id_publicacion = ?;

-- name: DeletePublicacion :exec
DELETE FROM publicacion
WHERE id_publicacion = ?;

-- name: ListPublicaciones :many
SELECT * FROM publicacion;


-- name: AprobarPublicacion :exec
UPDATE publicacion
SET 
    estado = 'aprobada',
    fecha_aprobacion = CURRENT_TIMESTAMP
WHERE id_publicacion = ?;

-- name: RechazarPublicacion :exec
UPDATE publicacion
SET 
    estado = 'rechazada'
WHERE id_publicacion = ?;

