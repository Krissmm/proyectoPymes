-- name: CrearDenuncia :execresult
INSERT INTO denuncia (
    id_publicacion,
    id_usuario,
    motivo,
    estado
) VALUES (
    ?, ?, ?, ?
);

-- name: GetDenunciasById :one
SELECT *
FROM denuncia
WHERE id_denuncia = ?
LIMIT 1;

-- name: GetALLDenuncias :many
SELECT *
FROM denuncia
ORDER BY fecha DESC;

-- name: GetDenunciasByPublicacion :many
SELECT *
FROM denuncia
WHERE id_publicacion = ?;

-- name: GetDenunciasByUsuario :many
SELECT *
FROM denuncia
WHERE id_usuario = ?;

-- name: UpdateDenunciaEstado :exec
UPDATE denuncia
SET
    estado = ?,
    respuesta_admin = ?,
    fecha_solucion = CURRENT_TIMESTAMP
WHERE id_denuncia = ?;

-- name: DeleteDenuncia :exec
DELETE FROM denuncia
WHERE id_denuncia = ?;

-- name: GetDenunciasPendientes :many
SELECT 
    d.id_denuncia,
    d.motivo,
    d.fecha,
    d.estado,
    d.id_publicacion,
    d.id_usuario,
    d.respuesta_admin,
    d.fecha_solucion,
    p.titulo as publicacion_titulo,
    u.nombre as usuario_nombre,
    u.apellidos as usuario_apellidos,
    u.email as usuario_email
FROM denuncia d
INNER JOIN publicacion p ON d.id_publicacion = p.id_publicacion
INNER JOIN usuario u ON d.id_usuario = u.id_usuario
WHERE d.estado = 'pendiente'
ORDER BY d.fecha DESC;
