package services_test

import (
	"testing"
	"time"

	"gympro/internal/models"
	"gympro/internal/services"
)

// El historial del punto de venta manda los límites como ISO ("…T…Z"), mientras
// que sales.date mezcla el texto de CURRENT_TIMESTAMP ("… …") con el RFC3339 que
// escribió Rust. Comparados como texto, ' ' < 'T' excluye siempre el mismo día,
// así que GetSales normaliza con datetime() en ambos lados.
func TestGetSalesRangeWithMixedDateFormats(t *testing.T) {
	database := openTestDB(t)
	products := services.NewProductService(database)
	sales := services.NewSaleService(database)

	product, err := products.CreateProduct(models.CreateProductDto{Name: "Café", Price: 25, Stock: 10})
	if err != nil {
		t.Fatalf("create product: %v", err)
	}
	ids := []string{}
	for range 2 {
		sale, err := sales.ProcessSale(models.CreateSaleDto{
			Items:         []models.CreateSaleItemDto{{ProductID: product.ID, Quantity: 1, PriceAtSale: 25}},
			PaymentMethod: ptrTo("cash"),
		})
		if err != nil {
			t.Fatalf("process sale: %v", err)
		}
		ids = append(ids, sale.ID)
	}

	ahora := time.Now().UTC()
	formatos := []string{
		ahora.Format("2006-01-02 15:04:05"),
		ahora.Format("2006-01-02T15:04:05.000Z"),
	}
	for i, id := range ids {
		if _, err := database.Exec("UPDATE sales SET date = ? WHERE id = ?", formatos[i], id); err != nil {
			t.Fatalf("fijando date %s: %v", id, err)
		}
	}

	local := time.Now()
	inicio := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, local.Location()).UTC()
	fin := time.Date(local.Year(), local.Month(), local.Day(), 23, 59, 59, 999000000, local.Location()).UTC()
	start, end := inicio.Format("2006-01-02T15:04:05.000Z"), fin.Format("2006-01-02T15:04:05.000Z")

	hoy, err := sales.GetSales(&start, &end)
	if err != nil {
		t.Fatalf("GetSales(hoy): %v", err)
	}
	if len(hoy) != 2 {
		t.Fatalf("ventas del día esperando 2 con ambos formatos, got %d (%v | %v)", len(hoy), start, end)
	}

	ayer := inicio.Add(-time.Second)
	ventanaAyer := ayer.Format("2006-01-02T15:04:05.000Z")
	if viejo, err := sales.GetSales(&ventanaAyer, &ventanaAyer); err != nil {
		t.Fatalf("GetSales(ayer): %v", err)
	} else if len(viejo) != 0 {
		t.Errorf("el rango de ayer no debería traer la venta de hoy, got %d", len(viejo))
	}
}
