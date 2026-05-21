-- name: CreateResena :exec
INSERT INTO resena (id_publicacion, id_usuario, calificacion, comentario)
VALUES (?, ?, ?, ?);

-- name: GetResenasByPublicacion :many
SELECT calificacion, comentario, fecha 
FROM resena 
WHERE id_publicacion = ?;

-- name: UpdateResena :exec
UPDATE resena
SET calificacion = ?, comentario = ?
WHERE id_resena = ?;

-- name: DeleteResena :exec
DELETE FROM resena
WHERE id_resena = ?;
