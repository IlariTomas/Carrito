package models

import (
	"database/sql"
)

type ItemVenta struct {
	Imagen         string
	NombreProducto string
	Cantidad       int32
	Precio         string
	Total          float64
}

type VentaAgrupada struct {
	IDVenta int32
	Fecha   sql.NullTime
	Total   float64
	Items   []ItemVenta
}
