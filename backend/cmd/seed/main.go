// Command seed fills the database with realistic demo data. Safe to run more than once.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"

	"sewagear/internal/apperr"
	"sewagear/internal/concepts/category"
	"sewagear/internal/concepts/gear"
	"sewagear/internal/concepts/user"
	"sewagear/internal/config"
	"sewagear/internal/db"
)

func main() {
	ctx := context.Background()
	cfg, err := config.Load()
	check(err)
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	check(err)
	defer pool.Close()
	check(db.Migrate(pool))

	users, cats, gears := user.NewService(pool), category.NewService(pool), gear.NewService(pool)

	for _, u := range []struct{ email, name, role string }{
		{"admin@sewagear.id", "Admin SewaGear", user.RoleAdmin},
		{"staff@sewagear.id", "Petugas Gudang", user.RoleStaff},
		{"budi@sewagear.id", "Budi Pendaki", user.RoleCustomer},
	} {
		created, err := users.Register(ctx, u.email, u.name, "Password123!")
		if errors.Is(err, apperr.ErrConflict) {
			continue
		}
		check(err)
		if u.role != user.RoleCustomer {
			_, err = users.ChangeRole(ctx, created.ID, u.role)
			check(err)
		}
	}

	existing, err := gears.List(ctx, gear.Filter{Limit: 1})
	check(err)
	if len(existing) > 0 {
		fmt.Println("gear already seeded; done")
		return
	}

	ids := map[string]int64{}
	for _, c := range []struct{ name, desc string }{
		{"Tenda", "Tenda dome dan tenda keluarga"},
		{"Carrier & Tas", "Tas gunung dan daypack"},
		{"Perlengkapan Masak", "Kompor, nesting, dan peralatan makan"},
		{"Penerangan", "Headlamp dan lampu tenda"},
		{"Tidur", "Sleeping bag, matras, dan hammock"},
	} {
		created, err := cats.Create(ctx, c.name, c.desc)
		check(err)
		ids[c.name] = created.ID
	}

	for _, g := range []struct {
		cat, name, desc string
		price, stock    int64
	}{
		{"Tenda", "Tenda Dome 2 Orang", "Double layer, tahan hujan, 2.1 kg", 45000, 6},
		{"Tenda", "Tenda Dome 4 Orang", "Cocok untuk keluarga kecil, 3.8 kg", 75000, 4},
		{"Carrier & Tas", "Carrier 60L", "Frame internal, rain cover termasuk", 40000, 8},
		{"Carrier & Tas", "Daypack 25L", "Ringan untuk summit attack", 20000, 10},
		{"Perlengkapan Masak", "Kompor Portable + Gas", "Kompor lipat dengan 1 tabung gas", 25000, 7},
		{"Perlengkapan Masak", "Nesting Set 4 in 1", "Panci, wajan, dan alat makan", 20000, 9},
		{"Penerangan", "Headlamp 300 Lumen", "Rechargeable, 3 mode cahaya", 15000, 12},
		{"Tidur", "Sleeping Bag Polar", "Nyaman hingga 10°C", 25000, 10},
		{"Tidur", "Matras Gulung", "Busa EVA, ringan", 10000, 15},
		{"Tidur", "Hammock + Strap", "Kapasitas 200 kg", 20000, 6},
	} {
		_, err := gears.Create(ctx, gear.Input{CategoryID: ids[g.cat], Name: g.name, Description: g.desc, DailyPrice: g.price, Stock: g.stock})
		check(err)
	}
	fmt.Println("seed complete. Logins (password Password123!): admin@sewagear.id, staff@sewagear.id, budi@sewagear.id")
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
