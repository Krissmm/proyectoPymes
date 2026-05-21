-- name: CreateImagen :exec
INSERT INTO imagen 
(id_publicacion, url) 
VALUES (?, ?);