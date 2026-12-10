package seeders

import (
	"context"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

func products(ctx context.Context) error {
	catalog := []struct {
		name        string
		description string
		price       string
		stock       int64
		status      models.ProductStatus
	}{
		{"Mechanical Keyboard", "Hot-swappable 75% board with tactile switches.", "129.99", 42, models.ProductActive},
		{"4K Monitor", "27-inch IPS panel with USB-C power delivery.", "449.00", 15, models.ProductActive},
		{"Ergonomic Mouse", "Vertical wireless mouse with adjustable DPI.", "59.90", 120, models.ProductActive},
		{"Standing Desk", "Electric sit-stand desk, 160 x 80 cm.", "389.00", 8, models.ProductActive},
		{"Noise Cancelling Headphones", "Over-ear Bluetooth headphones, 30 hour battery.", "279.00", 33, models.ProductActive},
		{"Webcam 1080p", "Full HD webcam with a privacy shutter.", "69.50", 0, models.ProductActive},
		{"USB-C Docking Station", "11-in-1 dock with dual HDMI and Ethernet.", "149.00", 27, models.ProductActive},
		{"Laptop Stand", "Foldable aluminium stand for 13 to 17 inch laptops.", "39.99", 200, models.ProductActive},
		{"Desk Lamp", "LED lamp with adjustable colour temperature.", "44.95", 64, models.ProductActive},
		{"Wireless Charger", "15W Qi charging pad with a braided cable.", "24.99", 150, models.ProductActive},
		{"Portable SSD 1TB", "USB 3.2 external drive, 1050 MB/s reads.", "119.00", 0, models.ProductActive},
		{"Office Chair", "Mesh back chair with lumbar support.", "259.00", 12, models.ProductActive},
		{"Bluetooth Speaker", "Waterproof speaker with 12 hour playtime.", "79.00", 58, models.ProductActive},
		{"Smart Power Strip", "Six outlets with app-controlled schedules.", "34.50", 76, models.ProductActive},
		{"Microphone USB", "Cardioid condenser microphone for podcasts.", "99.00", 21, models.ProductDraft},
		{"Monitor Arm", "Gas spring arm that holds up to 9 kg.", "89.00", 35, models.ProductDraft},
		{"Cable Organizer Kit", "Velcro ties, clips, and a cable sleeve.", "12.99", 300, models.ProductDraft},
		{"Graphics Tablet", "10-inch pen tablet with 8192 pressure levels.", "74.00", 0, models.ProductDraft},
		{"Mini Projector", "720p portable projector, first generation.", "199.00", 5, models.ProductArchived},
		{"Wired Earbuds", "Discontinued in-ear model with a 3.5 mm jack.", "14.00", 18, models.ProductArchived},
	}

	items := make([]models.Product, len(catalog))
	for i, entry := range catalog {
		items[i] = models.Product{
			Name:        entry.name,
			Slug:        strings.ToLower(strings.ReplaceAll(entry.name, " ", "-")),
			Description: &entry.description,
			Price:       numeric.MustParse(entry.price),
			Stock:       entry.stock,
			Status:      entry.status,
		}
	}

	return model.CreateMany(ctx, items)
}
