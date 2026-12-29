/* INSERT */
-- name: CreateProd :one
INSERT INTO producto (nombre_producto, descripcion, precio, stock, categoria, imagen) VALUES ($1,$2, $3, $4, $5, $6) RETURNING *;

-- name: CreateUser :one
INSERT INTO usuario (nombre_usuario, email) VALUES ($1, $2) RETURNING *;

-- name: CreateAdmin :one
INSERT INTO usuario (nombre_usuario, email, admin) VALUES ($1, $2, TRUE) RETURNING *;

-- name: CreateVenta :one
INSERT INTO venta (id_usuario) VALUES ($1) RETURNING id_venta;

-- name: CreateVentaDetalle :one
INSERT INTO venta_detalle (id_venta, id_producto, cantidad) VALUES ($1, $2, $3) RETURNING *;

-- name: AddToCart :one
INSERT INTO carrito (id_usuario, id_producto, cantidad) VALUES ($1, $2, $3) RETURNING *;

/* SELECT */
-- name: GetProd :one
SELECT * FROM producto WHERE id_producto = $1;

-- name: GetVenta :one
SELECT v.id_venta, v.id_usuario, v.fecha, vd.id_producto, vd.cantidad, v.total
FROM venta v JOIN venta_detalle vd ON v.id_venta = vd.id_venta
WHERE v.id_venta = $1;

-- name: GetVenta_usuario :one
SELECT v.*, vd.* FROM venta v JOIN venta_detalle vd ON v.id_venta = vd.id_venta WHERE id_usuario = $1 order by v.fecha desc;

-- name: GetUserByEmail :one
SELECT * FROM usuario WHERE email = $1;

-- name: GetUser :one
SELECT * FROM usuario WHERE id_usuario = $1;

-- name: ListProd :many
SELECT * FROM producto ORDER BY nombre_producto;

-- name: ListUsers :many
SELECT * FROM usuario ORDER BY nombre_usuario;

-- name: ListVentasUsuario :many
SELECT v.id_venta, v.fecha, p.imagen ,p.nombre_producto, p.precio, vd.cantidad, v.total
FROM venta v JOIN venta_detalle vd ON v.id_venta = vd.id_venta
JOIN producto p ON vd.id_producto = p.id_producto
WHERE v.id_usuario = $1
ORDER BY v.fecha DESC, v.id_venta;

-- name: ListVentas :many
SELECT v.id_venta, v.fecha, p.imagen ,p.nombre_producto, p.precio, vd.cantidad, v.total
FROM venta v JOIN venta_detalle vd ON v.id_venta = vd.id_venta
JOIN producto p ON vd.id_producto = p.id_producto
ORDER BY v.fecha;

-- name: ListProductsByPriceAsc :many
SELECT id_producto, nombre_producto, descripcion, precio, stock, categoria, imagen FROM producto ORDER BY precio ASC;

-- name: ListProductsByPriceDesc :many
SELECT id_producto, nombre_producto, descripcion, precio, stock, categoria, imagen FROM producto ORDER BY precio DESC;

-- name: GetCartItems :many
SELECT c.*, p.nombre_producto, p.precio FROM carrito c JOIN producto p ON c.id_producto = p.id_producto WHERE c.id_usuario = $1;

-- name: GetCartItemByUserAndProduct :one
SELECT * FROM carrito WHERE id_usuario = $1 AND id_producto = $2;

/* UPDATE */
-- name: UpdateProducto :exec
UPDATE producto SET nombre_producto = $2, descripcion = $3, stock = $4, precio = $5, categoria = $6, imagen = $7 WHERE id_producto = $1;

-- name: UpdateProductoPrecio :exec
UPDATE producto SET precio = $2 WHERE id_producto = $1;

-- name: UpdateProductoStock :exec
UPDATE producto SET stock = $2 WHERE id_producto = $1;

-- name: UpdateUser :exec
UPDATE usuario SET nombre_usuario = $2, email = $3 WHERE id_usuario = $1;

-- name: UpdateVentaDetalle :exec
UPDATE venta_detalle SET cantidad = $3 WHERE id_venta = $1 AND id_producto = $2;

-- name: UpdateCartItem :exec
UPDATE carrito SET cantidad = $2 WHERE id_item = $1;

/* DELETE */
-- name: DeleteProd :exec
DELETE FROM producto WHERE id_producto = $1;

-- name: DeleteUser :exec
DELETE FROM usuario WHERE id_usuario = $1;

-- name: DeleteVenta :exec
DELETE FROM venta WHERE id_venta = $1;

-- name: DeleteProdCarrito :exec
DELETE FROM carrito WHERE id_item = $1;

-- name: DeleteCart :exec
DELETE FROM carrito WHERE id_usuario = $1;






