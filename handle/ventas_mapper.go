package handle

import (
	"strconv"
	"strings"

	sqlc "carrito.com/db/sqlc"
	"carrito.com/models"
)

func agruparVentas(rows []sqlc.ListVentasUsuarioRow) []models.VentaAgrupada {
	ventas := make([]models.VentaAgrupada, 0)
	indicePorID := make(map[int32]int)

	for _, row := range rows {
		idx, existe := indicePorID[row.IDVenta]
		if !existe {
			idx = len(ventas)
			indicePorID[row.IDVenta] = idx
			ventas = append(ventas, models.VentaAgrupada{
				IDVenta: row.IDVenta,
				Fecha:   row.Fecha,
				Items:   make([]models.ItemVenta, 0),
			})
		}
		precio, err := strconv.ParseFloat(strings.TrimSpace(row.Precio), 64)
		if err != nil {
			// manejá o logueá el error según corresponda
		}
		subtotal := float64(precio) * float64(row.Cantidad)
		ventas[idx].Total += subtotal

		ventas[idx].Items = append(ventas[idx].Items, models.ItemVenta{
			Imagen:         row.Imagen,
			NombreProducto: row.NombreProducto,
			Cantidad:       row.Cantidad,
			Precio:         row.Precio,
			Total:          subtotal,
		})
	}

	return ventas
}
