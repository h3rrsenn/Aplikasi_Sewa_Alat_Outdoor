package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"sewagear/internal/api"
	"sewagear/internal/concepts/category"
	"sewagear/internal/concepts/gear"
	"sewagear/internal/concepts/payment"
	"sewagear/internal/concepts/rental"
	"sewagear/internal/concepts/review"
	"sewagear/internal/concepts/session"
	"sewagear/internal/concepts/user"
	"sewagear/internal/integrations/qris"
	"sewagear/internal/syncs"
	"sewagear/internal/testutil"
)

const origin = "http://localhost:3000"

type env struct {
	t   *testing.T
	srv *httptest.Server
	s   *syncs.Syncs
}

func newEnv(t *testing.T, opt api.Options) *env {
	t.Helper()
	pool := testutil.Pool(t)
	s := &syncs.Syncs{
		Users: user.NewService(pool), Sessions: session.NewService(pool), Categories: category.NewService(pool),
		Gears: gear.NewService(pool), Rentals: rental.NewService(pool), Payments: payment.NewService(pool),
		Reviews: review.NewService(pool), SessionTTL: time.Hour,
	}
	opt.FrontendOrigin = origin
	if opt.AuthRatePerMin == 0 {
		opt.AuthRatePerMin = 1000
	}
	opt.WriteRatePerMin, opt.GeneralRatePerMin = 10000, 10000
	srv := httptest.NewServer(api.New(s, opt).Router())
	t.Cleanup(srv.Close)
	return &env{t: t, srv: srv, s: s}
}

// client is one browser-like session (own cookie jar).
type client struct {
	e *env
	h *http.Client
}

func (e *env) client() *client {
	jar, _ := cookiejar.New(nil)
	return &client{e: e, h: &http.Client{Jar: jar}}
}

type obj = map[string]any

func (c *client) do(method, path string, body any, hdr ...string) (int, any) {
	c.e.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.e.srv.URL+"/api/v1"+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	res, err := c.h.Do(req)
	if err != nil {
		c.e.t.Fatal(err)
	}
	defer res.Body.Close()
	var out any
	_ = json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func (c *client) expect(want int, method, path string, body any) any {
	c.e.t.Helper()
	got, out := c.do(method, path, body)
	if got != want {
		c.e.t.Fatalf("%s %s = %d, want %d (%v)", method, path, got, want, out)
	}
	return out
}

func id(v any) int64 { return int64(v.(obj)["id"].(float64)) }

// as registers (or promotes) a user and returns a logged-in client.
func (e *env) as(email, role string) *client {
	c := e.client()
	u := c.expect(201, "POST", "/auth/register", obj{"email": email, "name": "Tester " + role, "password": "password123"})
	if role != "customer" {
		if _, err := e.s.Users.ChangeRole(context.Background(), id(u), role); err != nil {
			e.t.Fatal(err)
		}
	}
	return c
}

func (e *env) seedGear(stock int64) int64 {
	c, err := e.s.Categories.Create(context.Background(), fmt.Sprintf("cat-%d", time.Now().UnixNano()), "")
	if err != nil {
		e.t.Fatal(err)
	}
	g, err := e.s.Gears.Create(context.Background(), gear.Input{CategoryID: c.ID, Name: "Tenda Dome", DailyPrice: 10000, Stock: stock})
	if err != nil {
		e.t.Fatal(err)
	}
	return g.ID
}

func dates(from, to int) (string, string) {
	d := time.Now().UTC().Truncate(24 * time.Hour)
	return d.AddDate(0, 0, from).Format("2006-01-02"), d.AddDate(0, 0, to).Format("2006-01-02")
}

func rentalBody(gearID int64, qty int) obj {
	s, e := dates(5, 7)
	return obj{"start_date": s, "end_date": e, "items": []obj{{"gear_id": gearID, "quantity": qty}}}
}

// ---------------- Feature: authentication ----------------

func TestAuthEndpoints(t *testing.T) {
	e := newEnv(t, api.Options{})
	c := e.client()
	t.Run("register/ok_then_me", func(t *testing.T) {
		c.expect(201, "POST", "/auth/register", obj{"email": "a@x.id", "name": "Andi", "password": "password123"})
		me := c.expect(200, "GET", "/auth/me", nil).(obj)
		if me["role"] != "customer" || me["password_hash"] != nil {
			t.Errorf("unexpected me payload %v", me)
		}
	})
	t.Run("register/requires_unique_email_409", func(t *testing.T) {
		e.client().expect(409, "POST", "/auth/register", obj{"email": "a@x.id", "name": "Andi", "password": "password123"})
	})
	t.Run("register/requires_valid_input_400", func(t *testing.T) {
		e.client().expect(400, "POST", "/auth/register", obj{"email": "bad", "name": "A", "password": "x"})
	})
	t.Run("register/rejects_unknown_fields_400", func(t *testing.T) {
		e.client().expect(400, "POST", "/auth/register", obj{"email": "z@x.id", "name": "Zed", "password": "password123", "role": "admin"})
	})
	t.Run("login/requires_correct_password_401", func(t *testing.T) {
		e.client().expect(401, "POST", "/auth/login", obj{"email": "a@x.id", "password": "wrong-password"})
	})
	t.Run("login/ok", func(t *testing.T) {
		e.client().expect(200, "POST", "/auth/login", obj{"email": "a@x.id", "password": "password123"})
	})
	t.Run("me/requires_login_401", func(t *testing.T) { e.client().expect(401, "GET", "/auth/me", nil) })
	t.Run("logout/invalidates_session", func(t *testing.T) {
		c.expect(204, "POST", "/auth/logout", nil)
		c.expect(401, "GET", "/auth/me", nil)
	})
	t.Run("profile/ok_update_name", func(t *testing.T) {
		c.expect(200, "POST", "/auth/login", obj{"email": "a@x.id", "password": "password123"})
		got := c.expect(200, "PATCH", "/users/me", obj{"name": "Andi Baru"}).(obj)
		if got["name"] != "Andi Baru" {
			t.Errorf("name = %v", got["name"])
		}
	})
}

func TestAuthRateLimit(t *testing.T) {
	e := newEnv(t, api.Options{AuthRatePerMin: 3})
	c := e.client()
	for i := 0; i < 3; i++ {
		c.expect(401, "POST", "/auth/login", obj{"email": "no@x.id", "password": "password123"})
	}
	c.expect(429, "POST", "/auth/login", obj{"email": "no@x.id", "password": "password123"})
}

// ---------------- Feature: catalog + authorization ----------------

func TestCatalogEndpoints(t *testing.T) {
	e := newEnv(t, api.Options{})
	staff, admin, cust, anon := e.as("st@x.id", "staff"), e.as("ad@x.id", "admin"), e.as("cu@x.id", "customer"), e.client()
	var catID, gearID int64
	t.Run("categories/ok_staff_creates", func(t *testing.T) {
		catID = id(staff.expect(201, "POST", "/categories", obj{"name": "Tenda", "description": "d"}))
	})
	t.Run("categories/requires_staff_role_403", func(t *testing.T) {
		cust.expect(403, "POST", "/categories", obj{"name": "Hack"})
	})
	t.Run("categories/requires_login_401", func(t *testing.T) {
		anon.expect(401, "POST", "/categories", obj{"name": "Hack"})
	})
	t.Run("gears/ok_staff_creates", func(t *testing.T) {
		gearID = id(staff.expect(201, "POST", "/gears", obj{"category_id": catID, "name": "Tenda Dome 2P", "description": "d", "daily_price": 45000, "stock": 4}))
		staff.expect(201, "POST", "/gears", obj{"category_id": catID, "name": "Tenda Dome 4P", "daily_price": 75000, "stock": 2})
		staff.expect(201, "POST", "/gears", obj{"category_id": catID, "name": "Carrier 60L", "daily_price": 40000, "stock": 2})
	})
	t.Run("gears/requires_valid_input_400", func(t *testing.T) {
		staff.expect(400, "POST", "/gears", obj{"category_id": catID, "name": "X", "daily_price": -5, "stock": 1})
	})
	t.Run("gears/requires_existing_category_400", func(t *testing.T) {
		staff.expect(400, "POST", "/gears", obj{"category_id": 9999, "name": "Orphan", "daily_price": 1, "stock": 1})
	})
	t.Run("gears/public_list_with_search", func(t *testing.T) {
		got := anon.expect(200, "GET", "/gears?q=tenda", nil).([]any)
		if len(got) != 2 {
			t.Errorf("search returned %d, want 2", len(got))
		}
	})
	t.Run("gears/public_list_pagination", func(t *testing.T) {
		if n := len(anon.expect(200, "GET", "/gears?limit=2", nil).([]any)); n != 2 {
			t.Errorf("page 1 = %d", n)
		}
		if n := len(anon.expect(200, "GET", "/gears?limit=2&offset=2", nil).([]any)); n != 1 {
			t.Errorf("page 2 = %d", n)
		}
	})
	t.Run("gears/requires_valid_query_params_400", func(t *testing.T) {
		anon.expect(400, "GET", "/gears?limit=1000", nil)
		anon.expect(400, "GET", "/gears?category_id=abc", nil)
	})
	t.Run("gears/ok_get_and_availability", func(t *testing.T) {
		anon.expect(200, "GET", fmt.Sprintf("/gears/%d", gearID), nil)
		s, en := dates(5, 6)
		got := anon.expect(200, "GET", fmt.Sprintf("/gears/%d/availability?start=%s&end=%s", gearID, s, en), nil).(obj)
		if got["available"].(float64) != 4 {
			t.Errorf("available = %v", got["available"])
		}
		anon.expect(400, "GET", fmt.Sprintf("/gears/%d/availability?start=bad&end=%s", gearID, en), nil)
	})
	t.Run("gears/requires_existing_id_404", func(t *testing.T) { anon.expect(404, "GET", "/gears/9999", nil) })
	t.Run("gears/ok_staff_updates", func(t *testing.T) {
		staff.expect(200, "PUT", fmt.Sprintf("/gears/%d", gearID), obj{"category_id": catID, "name": "Tenda Dome 2P", "daily_price": 50000, "stock": 5})
	})
	t.Run("gears/delete_requires_admin_role_403", func(t *testing.T) {
		staff.expect(403, "DELETE", fmt.Sprintf("/gears/%d", gearID), nil)
	})
	t.Run("gears/ok_admin_archives", func(t *testing.T) {
		admin.expect(204, "DELETE", fmt.Sprintf("/gears/%d", gearID), nil)
		anon.expect(404, "GET", fmt.Sprintf("/gears/%d", gearID), nil)
	})
	t.Run("admin_gears/lists_archived_for_staff", func(t *testing.T) {
		count := func(status string) int {
			return len(staff.expect(200, "GET", "/admin/gears?status="+status, nil).([]any))
		}
		if count("active") != 2 || count("archived") != 1 || count("all") != 3 {
			t.Errorf("unexpected counts active=%d archived=%d all=%d", count("active"), count("archived"), count("all"))
		}
		staff.expect(400, "GET", "/admin/gears?status=deleted", nil)
		cust.expect(403, "GET", "/admin/gears", nil)
		anon.expect(401, "GET", "/admin/gears", nil)
	})
	t.Run("restore/requires_admin_role_403", func(t *testing.T) {
		staff.expect(403, "POST", fmt.Sprintf("/gears/%d/restore", gearID), nil)
	})
	t.Run("restore/ok_admin_brings_gear_back", func(t *testing.T) {
		admin.expect(204, "POST", fmt.Sprintf("/gears/%d/restore", gearID), nil)
		anon.expect(200, "GET", fmt.Sprintf("/gears/%d", gearID), nil)
	})
	t.Run("restore/requires_archived_gear_404", func(t *testing.T) {
		admin.expect(404, "POST", fmt.Sprintf("/gears/%d/restore", gearID), nil)
	})
	t.Run("categories/delete_blocked_while_in_use_409", func(t *testing.T) {
		admin.expect(409, "DELETE", fmt.Sprintf("/categories/%d", catID), nil)
	})
	t.Run("users/requires_admin_role_403", func(t *testing.T) {
		staff.expect(403, "GET", "/users", nil)
	})
	t.Run("users/ok_admin_lists_users", func(t *testing.T) {
		if n := len(admin.expect(200, "GET", "/users", nil).([]any)); n != 3 {
			t.Errorf("users = %d", n)
		}
	})
	t.Run("users/role_change_endpoint_removed_404", func(t *testing.T) {
		admin.expect(404, "PATCH", "/users/1/role", obj{"role": "staff"})
	})
}

// ---------------- Feature: rental lifecycle ----------------

func TestRentalLifecycle(t *testing.T) {
	e := newEnv(t, api.Options{})
	staff, cust := e.as("st@x.id", "staff"), e.as("cu@x.id", "customer")
	g := e.seedGear(2)
	var rid int64
	path := func(s string) string { return fmt.Sprintf("/rentals/%d/%s", rid, s) }

	t.Run("create/ok_pending_with_server_side_price", func(t *testing.T) {
		got := cust.expect(201, "POST", "/rentals", rentalBody(g, 1)).(obj)
		rid = id(got)
		if got["status"] != "pending" || got["total_price"].(float64) != 30000 { // 10.000 x 3 days
			t.Errorf("unexpected rental %v", got)
		}
	})
	t.Run("create/requires_available_stock_409", func(t *testing.T) {
		cust.expect(409, "POST", "/rentals", rentalBody(g, 2))
	})
	t.Run("create/requires_valid_input_400", func(t *testing.T) {
		cust.expect(400, "POST", "/rentals", obj{"start_date": "tomorrow", "end_date": "x", "items": []obj{}})
	})
	t.Run("approve/requires_staff_role_403", func(t *testing.T) { cust.expect(403, "POST", path("approve"), nil) })
	t.Run("pickup/requires_approved_rental_409", func(t *testing.T) { staff.expect(409, "POST", path("pickup"), nil) })
	t.Run("approve/ok_staff", func(t *testing.T) { staff.expect(200, "POST", path("approve"), nil) })
	t.Run("pickup/requires_payment_409", func(t *testing.T) { staff.expect(409, "POST", path("pickup"), nil) })
	t.Run("payment/ok_owner_pays", func(t *testing.T) {
		cust.expect(400, "POST", path("payment"), obj{"method": "bitcoin"})
		p := cust.expect(201, "POST", path("payment"), obj{"method": "transfer"}).(obj)
		if p["status"] != "paid" {
			t.Errorf("payment = %v", p)
		}
	})
	t.Run("pickup_then_return/ok", func(t *testing.T) {
		staff.expect(200, "POST", path("pickup"), nil)
		staff.expect(200, "POST", path("return"), nil)
		got := cust.expect(200, "GET", fmt.Sprintf("/rentals/%d", rid), nil).(obj)
		if got["status"] != "returned" || len(got["items"].([]any)) != 1 {
			t.Errorf("rental = %v", got)
		}
	})
	t.Run("return/requires_open_rental_409", func(t *testing.T) { staff.expect(409, "POST", path("return"), nil) })
	t.Run("list/filters_by_status_and_validates", func(t *testing.T) {
		if n := len(cust.expect(200, "GET", "/rentals?status=returned", nil).([]any)); n != 1 {
			t.Errorf("returned = %d", n)
		}
		cust.expect(400, "GET", "/rentals?status=lost", nil)
	})
}

func TestRentalAuthorization(t *testing.T) {
	e := newEnv(t, api.Options{})
	staff, a, b, anon := e.as("st@x.id", "staff"), e.as("a@x.id", "customer"), e.as("b@x.id", "customer"), e.client()
	g := e.seedGear(5)
	rid := id(a.expect(201, "POST", "/rentals", rentalBody(g, 1)))
	own := fmt.Sprintf("/rentals/%d", rid)
	t.Run("get/requires_login_401", func(t *testing.T) { anon.expect(401, "GET", own, nil) })
	t.Run("get/requires_owner_403", func(t *testing.T) { b.expect(403, "GET", own, nil) })
	t.Run("payment_view/requires_owner_403", func(t *testing.T) { b.expect(403, "GET", own+"/payment", nil) })
	t.Run("cancel/requires_owner_403", func(t *testing.T) { b.expect(403, "POST", own+"/cancel", nil) })
	t.Run("get/ok_staff_sees_any", func(t *testing.T) { staff.expect(200, "GET", own, nil) })
	t.Run("list/customer_sees_only_own", func(t *testing.T) {
		if n := len(b.expect(200, "GET", "/rentals", nil).([]any)); n != 0 {
			t.Errorf("b sees %d rentals", n)
		}
		if n := len(staff.expect(200, "GET", "/rentals", nil).([]any)); n != 1 {
			t.Errorf("staff sees %d rentals", n)
		}
	})
	t.Run("create/requires_customer_role_403", func(t *testing.T) {
		staff.expect(403, "POST", "/rentals", rentalBody(g, 1))
	})
	t.Run("pay/requires_owner_403", func(t *testing.T) {
		staff.expect(200, "POST", own+"/approve", nil)
		b.expect(403, "POST", own+"/payment", obj{"method": "cash"})
	})
	t.Run("pay/requires_customer_role_403", func(t *testing.T) {
		staff.expect(403, "POST", own+"/payment", obj{"method": "cash"})
	})
}

func TestPaymentRefundOnCancel(t *testing.T) {
	e := newEnv(t, api.Options{})
	staff, cust := e.as("st@x.id", "staff"), e.as("cu@x.id", "customer")
	g := e.seedGear(5)
	rid := id(cust.expect(201, "POST", "/rentals", rentalBody(g, 1)))
	base := fmt.Sprintf("/rentals/%d", rid)
	t.Run("pay/requires_approval_first_409", func(t *testing.T) { cust.expect(409, "POST", base+"/payment", obj{"method": "cash"}) })
	staff.expect(200, "POST", base+"/approve", nil)
	cust.expect(201, "POST", base+"/payment", obj{"method": "cash"})
	t.Run("cancel/ok_refunds_payment", func(t *testing.T) {
		cust.expect(200, "POST", base+"/cancel", nil)
		p := cust.expect(200, "GET", base+"/payment", nil).(obj)
		if p["status"] != "refunded" {
			t.Errorf("payment = %v", p)
		}
	})
	t.Run("payment/requires_existing_payment_404", func(t *testing.T) {
		rid2 := id(cust.expect(201, "POST", "/rentals", rentalBody(g, 1)))
		cust.expect(404, "GET", fmt.Sprintf("/rentals/%d/payment", rid2), nil)
	})
}

// ---------------- Feature: gear photo (one per gear, staff/admin) ----------------

func TestGearImage(t *testing.T) {
	e := newEnv(t, api.Options{})
	admin, staff, cust := e.as("ad@x.id", "admin"), e.as("st@x.id", "staff"), e.as("cu@x.id", "customer")
	g := e.seedGear(3)
	path := fmt.Sprintf("/gears/%d/image", g)
	png := pngBytes(200)

	t.Run("image/public_404_without_photo", func(t *testing.T) {
		if code, _, _ := e.client().raw("GET", path, nil); code != 404 {
			t.Errorf("status = %d, want 404", code)
		}
	})
	t.Run("image/requires_login_401", func(t *testing.T) {
		if code, _, _ := e.client().raw("PUT", path, png); code != 401 {
			t.Errorf("status = %d, want 401", code)
		}
	})
	t.Run("image/requires_staff_role_403", func(t *testing.T) {
		if code, _, _ := cust.raw("PUT", path, png); code != 403 {
			t.Errorf("status = %d, want 403", code)
		}
	})
	t.Run("image/requires_existing_gear_404", func(t *testing.T) {
		if code, _, _ := staff.raw("PUT", fmt.Sprintf("/gears/%d/image", g+999), png); code != 404 {
			t.Errorf("status = %d, want 404", code)
		}
	})
	t.Run("image/requires_image_content_400", func(t *testing.T) {
		if code, _, _ := staff.raw("PUT", path, []byte("not an image")); code != 400 {
			t.Errorf("status = %d, want 400", code)
		}
	})
	t.Run("image/requires_max_512_KiB_400", func(t *testing.T) {
		if code, _, _ := staff.raw("PUT", path, pngBytes(600*1024)); code != 400 {
			t.Errorf("status = %d, want 400", code)
		}
	})
	t.Run("image/ok_staff_upload_sets_version", func(t *testing.T) {
		code, _, body := staff.raw("PUT", path, png)
		if code != 200 || !bytes.Contains(body, []byte(`"image_version":1`)) {
			t.Errorf("status = %d body = %s", code, body)
		}
	})
	t.Run("image/public_download", func(t *testing.T) {
		code, hdr, got := e.client().raw("GET", path, nil)
		if code != 200 || hdr.Get("Content-Type") != "image/png" || !bytes.Equal(got, png) {
			t.Errorf("status = %d, content-type = %s, equal = %v", code, hdr.Get("Content-Type"), bytes.Equal(got, png))
		}
	})
	t.Run("image/gear_exposes_version_in_catalog", func(t *testing.T) {
		got := e.client().expect(200, "GET", fmt.Sprintf("/gears/%d", g), nil).(obj)
		if got["image_version"] != float64(1) {
			t.Errorf("image_version = %v, want 1", got["image_version"])
		}
	})
	t.Run("image/replace_keeps_a_single_photo", func(t *testing.T) {
		code, _, body := admin.raw("PUT", path, png)
		if code != 200 || !bytes.Contains(body, []byte(`"image_version":2`)) {
			t.Errorf("status = %d body = %s", code, body)
		}
	})
	t.Run("image/delete_requires_staff_403", func(t *testing.T) {
		if code, _, _ := cust.raw("DELETE", path, nil); code != 403 {
			t.Errorf("status = %d, want 403", code)
		}
	})
	t.Run("image/delete_ok_then_404", func(t *testing.T) {
		if code, _, body := staff.raw("DELETE", path, nil); code != 200 || !bytes.Contains(body, []byte(`"image_version":0`)) {
			t.Errorf("delete status = %d body = %s", code, body)
		}
		if code, _, _ := e.client().raw("GET", path, nil); code != 404 {
			t.Errorf("get after delete = %d, want 404", code)
		}
		if code, _, _ := staff.raw("DELETE", path, nil); code != 404 {
			t.Errorf("second delete = %d, want 404", code)
		}
	})
}

// ---------------- Feature: reservation details and QRIS payment ----------------

func TestReservationAndQRIS(t *testing.T) {
	e := newEnv(t, api.Options{})
	staff, cust, other := e.as("st@x.id", "staff"), e.as("cu@x.id", "customer"), e.as("ot@x.id", "customer")
	g := e.seedGear(5)

	body := rentalBody(g, 1)
	body["pickup_time"], body["notes"] = "10:30", "Tolong siapkan rain cover"
	var rid int64
	t.Run("reservation/ok_stores_pickup_time_and_notes", func(t *testing.T) {
		got := cust.expect(201, "POST", "/rentals", body).(obj)
		rid = id(got)
		if got["pickup_time"] != "10:30" || got["notes"] != "Tolong siapkan rain cover" || got["status"] != "pending" {
			t.Errorf("unexpected reservation %v", got)
		}
	})
	t.Run("reservation/defaults_pickup_time", func(t *testing.T) {
		got := cust.expect(201, "POST", "/rentals", rentalBody(g, 1)).(obj)
		if got["pickup_time"] != "09:00" {
			t.Errorf("pickup_time = %v", got["pickup_time"])
		}
	})
	t.Run("reservation/requires_pickup_inside_opening_hours_400", func(t *testing.T) {
		bad := rentalBody(g, 1)
		bad["pickup_time"] = "22:00"
		cust.expect(400, "POST", "/rentals", bad)
	})
	t.Run("reservation/requires_valid_pickup_format_400", func(t *testing.T) {
		bad := rentalBody(g, 1)
		bad["pickup_time"] = "pagi"
		cust.expect(400, "POST", "/rentals", bad)
	})
	t.Run("reservation/requires_notes_within_limit_400", func(t *testing.T) {
		bad := rentalBody(g, 1)
		bad["notes"] = strings.Repeat("x", 301)
		cust.expect(400, "POST", "/rentals", bad)
	})

	base := fmt.Sprintf("/rentals/%d", rid)
	t.Run("detail/no_payment_deadline_before_approval", func(t *testing.T) {
		if _, ok := cust.expect(200, "GET", base, nil).(obj)["payment_due_at"]; ok {
			t.Error("payment_due_at must be absent while pending")
		}
	})
	staff.expect(200, "POST", base+"/approve", nil)
	t.Run("detail/payment_deadline_after_approval", func(t *testing.T) {
		if _, ok := cust.expect(200, "GET", base, nil).(obj)["payment_due_at"]; !ok {
			t.Error("payment_due_at must be present once approved")
		}
	})

	t.Run("qris/requires_renter_403", func(t *testing.T) { other.expect(403, "POST", base+"/payment", obj{"method": "qris"}) })
	t.Run("qris/creates_pending_payment_with_qr_payload", func(t *testing.T) {
		p := cust.expect(201, "POST", base+"/payment", obj{"method": "qris"}).(obj)
		payload, _ := p["qris_payload"].(string)
		if p["status"] != "pending" || p["method"] != "qris" || !qris.Valid(payload) || !strings.Contains(payload, "540530000") {
			t.Errorf("payment = %v", p)
		}
	})
	t.Run("qris/second_request_returns_same_payment", func(t *testing.T) {
		cust.expect(201, "POST", base+"/payment", obj{"method": "qris"})
	})
	t.Run("pickup/requires_confirmed_payment_409", func(t *testing.T) { staff.expect(409, "POST", base+"/pickup", nil) })
	t.Run("confirm/requires_staff_role_403", func(t *testing.T) { cust.expect(403, "POST", base+"/payment/confirm", nil) })
	t.Run("confirm/ok_staff", func(t *testing.T) {
		p := staff.expect(200, "POST", base+"/payment/confirm", nil).(obj)
		if p["status"] != "paid" {
			t.Errorf("payment = %v", p)
		}
	})
	t.Run("confirm/requires_pending_payment_409", func(t *testing.T) { staff.expect(409, "POST", base+"/payment/confirm", nil) })
	t.Run("pickup/ok_after_confirmation", func(t *testing.T) { staff.expect(200, "POST", base+"/pickup", nil) })
}

// ---------------- Feature: reviews ----------------

func TestReviewEndpoints(t *testing.T) {
	e := newEnv(t, api.Options{})
	staff, admin, cust, other := e.as("st@x.id", "staff"), e.as("ad@x.id", "admin"), e.as("cu@x.id", "customer"), e.as("ot@x.id", "customer")
	g := e.seedGear(5)
	revPath := fmt.Sprintf("/gears/%d/reviews", g)
	t.Run("create/requires_returned_rental_403", func(t *testing.T) {
		cust.expect(403, "POST", revPath, obj{"rating": 5, "comment": "bagus"})
	})
	rid := id(cust.expect(201, "POST", "/rentals", rentalBody(g, 1)))
	for _, step := range []string{"approve", "payment", "pickup", "return"} {
		switch step {
		case "payment":
			cust.expect(201, "POST", fmt.Sprintf("/rentals/%d/payment", rid), obj{"method": "cash"})
		default:
			staff.expect(200, "POST", fmt.Sprintf("/rentals/%d/%s", rid, step), nil)
		}
	}
	var rv int64
	t.Run("create/requires_valid_rating_400", func(t *testing.T) {
		cust.expect(400, "POST", revPath, obj{"rating": 9})
	})
	t.Run("create/ok_after_return", func(t *testing.T) {
		rv = id(cust.expect(201, "POST", revPath, obj{"rating": 5, "comment": "bagus"}))
	})
	t.Run("create/requires_one_review_409", func(t *testing.T) { cust.expect(409, "POST", revPath, obj{"rating": 4}) })
	t.Run("list/public", func(t *testing.T) {
		if n := len(e.client().expect(200, "GET", revPath, nil).([]any)); n != 1 {
			t.Errorf("reviews = %d", n)
		}
	})
	t.Run("delete/requires_owner_or_admin_403", func(t *testing.T) {
		other.expect(403, "DELETE", fmt.Sprintf("/reviews/%d", rv), nil)
	})
	t.Run("delete/ok_admin", func(t *testing.T) { admin.expect(204, "DELETE", fmt.Sprintf("/reviews/%d", rv), nil) })
	_ = review.Review{}
	_ = payment.StatusPaid
}

func TestReviewImages(t *testing.T) {
	e := newEnv(t, api.Options{})
	staff, admin, cust, other := e.as("st@x.id", "staff"), e.as("ad@x.id", "admin"), e.as("cu@x.id", "customer"), e.as("ot@x.id", "customer")
	g := e.seedGear(5)
	revPath := fmt.Sprintf("/gears/%d/reviews", g)
	rid := id(cust.expect(201, "POST", "/rentals", rentalBody(g, 1)))
	for _, step := range []string{"approve", "payment", "pickup", "return"} {
		if step == "payment" {
			cust.expect(201, "POST", fmt.Sprintf("/rentals/%d/payment", rid), obj{"method": "cash"})
		} else {
			staff.expect(200, "POST", fmt.Sprintf("/rentals/%d/%s", rid, step), nil)
		}
	}
	created := cust.expect(201, "POST", revPath, obj{"rating": 5, "comment": "bagus"}).(obj)
	if imgs, ok := created["images"].([]any); !ok || len(imgs) != 0 {
		t.Fatalf("new review images = %v, want an empty array", created["images"])
	}
	rv := id(created)
	imgPath := fmt.Sprintf("/reviews/%d/images", rv)
	png := pngBytes(200)

	t.Run("image/requires_login_401", func(t *testing.T) {
		if code, _, _ := e.client().raw("POST", imgPath, png); code != 401 {
			t.Errorf("status = %d, want 401", code)
		}
	})
	t.Run("image/requires_customer_403", func(t *testing.T) {
		if code, _, _ := staff.raw("POST", imgPath, png); code != 403 {
			t.Errorf("status = %d, want 403", code)
		}
	})
	t.Run("image/requires_author_403", func(t *testing.T) {
		if code, _, _ := other.raw("POST", imgPath, png); code != 403 {
			t.Errorf("status = %d, want 403", code)
		}
	})
	t.Run("image/requires_existing_review_404", func(t *testing.T) {
		if code, _, _ := cust.raw("POST", fmt.Sprintf("/reviews/%d/images", rv+999), png); code != 404 {
			t.Errorf("status = %d, want 404", code)
		}
	})
	t.Run("image/requires_image_content_400", func(t *testing.T) {
		if code, _, _ := cust.raw("POST", imgPath, []byte("<script>alert(1)</script>")); code != 400 {
			t.Errorf("status = %d, want 400", code)
		}
	})
	t.Run("image/requires_max_512_KiB_400", func(t *testing.T) {
		if code, _, _ := cust.raw("POST", imgPath, pngBytes(600*1024)); code != 400 {
			t.Errorf("status = %d, want 400", code)
		}
	})
	var first int64
	t.Run("image/ok_upload_three_then_409", func(t *testing.T) {
		for i := 0; i < 3; i++ {
			code, _, body := cust.raw("POST", imgPath, png)
			if code != 201 || !strings.Contains(string(body), fmt.Sprintf("/api/v1/reviews/%d/images/", rv)) {
				t.Fatalf("upload %d = %d %s", i+1, code, body)
			}
			if i == 0 {
				var m obj
				_ = json.Unmarshal(body, &m)
				first = id(m)
			}
		}
		if code, _, _ := cust.raw("POST", imgPath, png); code != 409 {
			t.Errorf("fourth upload status = %d, want 409", code)
		}
	})
	t.Run("image/public_download", func(t *testing.T) {
		code, hdr, got := e.client().raw("GET", fmt.Sprintf("%s/%d", imgPath, first), nil)
		if code != 200 || hdr.Get("Content-Type") != "image/png" || !bytes.Equal(got, png) {
			t.Fatalf("download = %d %s (%d bytes)", code, hdr.Get("Content-Type"), len(got))
		}
		if !strings.Contains(hdr.Get("Cache-Control"), "public") || hdr.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("headers: Cache-Control=%q nosniff=%q", hdr.Get("Cache-Control"), hdr.Get("X-Content-Type-Options"))
		}
	})
	t.Run("image/is_scoped_to_its_review_404", func(t *testing.T) {
		if code, _, _ := e.client().raw("GET", fmt.Sprintf("/reviews/%d/images/%d", rv+999, first), nil); code != 404 {
			t.Errorf("status = %d, want 404", code)
		}
	})
	t.Run("list/includes_photo_urls", func(t *testing.T) {
		rs := e.client().expect(200, "GET", revPath, nil).([]any)
		imgs, _ := rs[0].(obj)["images"].([]any)
		if len(imgs) != 3 || !strings.HasPrefix(imgs[0].(obj)["url"].(string), "/api/v1/reviews/") {
			t.Errorf("images = %v", imgs)
		}
	})
	t.Run("delete/requires_author_or_admin_403", func(t *testing.T) {
		other.expect(403, "DELETE", fmt.Sprintf("%s/%d", imgPath, first), nil)
	})
	t.Run("delete/ok_author_then_404", func(t *testing.T) {
		cust.expect(204, "DELETE", fmt.Sprintf("%s/%d", imgPath, first), nil)
		cust.expect(404, "DELETE", fmt.Sprintf("%s/%d", imgPath, first), nil)
	})
	t.Run("delete_review_removes_its_photos", func(t *testing.T) {
		_, _, body := e.client().raw("GET", revPath, nil)
		var rs []obj
		_ = json.Unmarshal(body, &rs)
		imgID := int64(rs[0]["images"].([]any)[0].(obj)["id"].(float64))
		admin.expect(204, "DELETE", fmt.Sprintf("/reviews/%d", rv), nil)
		if code, _, _ := e.client().raw("GET", fmt.Sprintf("%s/%d", imgPath, imgID), nil); code != 404 {
			t.Errorf("status = %d, want 404", code)
		}
	})
}

// ---------------- Security ----------------

func TestCSRFOriginCheck(t *testing.T) {
	e := newEnv(t, api.Options{})
	c := e.as("cu@x.id", "customer")
	t.Run("rejects_foreign_origin_403", func(t *testing.T) {
		got, _ := c.do("PATCH", "/users/me", obj{"name": "Evil Name"}, "Origin", "https://evil.example")
		if got != 403 {
			t.Errorf("status = %d, want 403", got)
		}
	})
	t.Run("rejects_cross_site_fetch_without_origin_403", func(t *testing.T) {
		got, _ := c.do("PATCH", "/users/me", obj{"name": "Evil Name"}, "Sec-Fetch-Site", "cross-site")
		if got != 403 {
			t.Errorf("status = %d, want 403", got)
		}
	})
	t.Run("allows_frontend_origin", func(t *testing.T) {
		got, _ := c.do("PATCH", "/users/me", obj{"name": "Good Name"}, "Origin", origin)
		if got != 200 {
			t.Errorf("status = %d, want 200", got)
		}
	})
}

func TestSecurityHeadersAndBodyLimit(t *testing.T) {
	e := newEnv(t, api.Options{CookieSecure: true})
	res, err := http.Get(e.srv.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	for h, want := range map[string]string{
		"X-Content-Type-Options": "nosniff", "X-Frame-Options": "DENY", "Referrer-Policy": "no-referrer",
	} {
		if got := res.Header.Get(h); got != want {
			t.Errorf("%s = %q, want %q", h, got, want)
		}
	}
	if res.Header.Get("Strict-Transport-Security") == "" || res.Header.Get("Content-Security-Policy") == "" {
		t.Error("missing HSTS or CSP header")
	}
	t.Run("oversized_body_rejected_400", func(t *testing.T) {
		big := `{"email":"a@x.id","name":"` + strings.Repeat("x", (1<<20)+2048) + `","password":"password123"}`
		got, _ := e.client().do("POST", "/auth/register", json.RawMessage(big))
		if got != 400 {
			t.Errorf("status = %d, want 400", got)
		}
	})
}

func TestSessionCookieFlags(t *testing.T) {
	e := newEnv(t, api.Options{CookieSecure: true, SameSite: http.SameSiteLaxMode})
	b, _ := json.Marshal(obj{"email": "a@x.id", "name": "Andi", "password": "password123"})
	res, err := http.Post(e.srv.URL+"/api/v1/auth/register", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	var found bool
	for _, ck := range res.Cookies() {
		if ck.Name == "sg_session" {
			found = true
			if !ck.HttpOnly || !ck.Secure || ck.SameSite != http.SameSiteLaxMode {
				t.Errorf("cookie flags wrong: %+v", ck)
			}
		}
	}
	if !found {
		t.Error("session cookie not set")
	}
}

// ---------------- Feature: profile (email, password, picture) ----------------

// raw sends a non-JSON body (used for image upload) and returns status, headers and body.
func (c *client) raw(method, path string, body []byte) (int, http.Header, []byte) {
	c.e.t.Helper()
	req, _ := http.NewRequest(method, c.e.srv.URL+"/api/v1"+path, bytes.NewReader(body))
	res, err := c.h.Do(req)
	if err != nil {
		c.e.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Header, b
}

func pngBytes(extra int) []byte { return append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, extra)...) }

func TestProfileEmailAndPassword(t *testing.T) {
	e := newEnv(t, api.Options{})
	c := e.as("a@x.id", "customer")
	e.as("taken@x.id", "customer")
	t.Run("email/requires_login_401", func(t *testing.T) {
		e.client().expect(401, "PATCH", "/users/me/email", obj{"email": "n@x.id", "password": "password123"})
	})
	t.Run("email/requires_valid_input_400", func(t *testing.T) {
		c.expect(400, "PATCH", "/users/me/email", obj{"email": "bad", "password": "password123"})
	})
	t.Run("email/requires_current_password_400", func(t *testing.T) {
		c.expect(400, "PATCH", "/users/me/email", obj{"email": "n@x.id", "password": "salah-banget"})
	})
	t.Run("email/requires_unique_email_409", func(t *testing.T) {
		c.expect(409, "PATCH", "/users/me/email", obj{"email": "taken@x.id", "password": "password123"})
	})
	t.Run("email/failed_change_keeps_the_session", func(t *testing.T) {
		c.expect(200, "GET", "/auth/me", nil)
	})
	t.Run("email/ok_signs_out_every_device_then_login_with_new_email", func(t *testing.T) {
		other := e.client()
		other.expect(200, "POST", "/auth/login", obj{"email": "a@x.id", "password": "password123"})
		other.expect(200, "GET", "/auth/me", nil)

		got := c.expect(200, "PATCH", "/users/me/email", obj{"email": "new@x.id", "password": "password123"}).(obj)
		if got["email"] != "new@x.id" {
			t.Errorf("email = %v", got["email"])
		}
		c.expect(401, "GET", "/auth/me", nil)     // this device must sign in again
		other.expect(401, "GET", "/auth/me", nil) // so must every other device
		e.client().expect(401, "POST", "/auth/login", obj{"email": "a@x.id", "password": "password123"})
		c.expect(200, "POST", "/auth/login", obj{"email": "new@x.id", "password": "password123"}) // c is signed in again for the next subtests
		c.expect(200, "GET", "/auth/me", nil)
	})
	t.Run("email/ok_clears_the_session_cookie", func(t *testing.T) {
		d := e.as("cookie@x.id", "customer")
		code, hdr, _ := d.raw("PATCH", "/users/me/email", []byte(`{"email":"cookie2@x.id","password":"password123"}`))
		sc := strings.Join(hdr.Values("Set-Cookie"), ";")
		if code != 200 || !strings.Contains(sc, "sg_session=") || !strings.Contains(sc, "Max-Age=0") {
			t.Errorf("status %d, Set-Cookie = %q (want the session cookie cleared)", code, sc)
		}
	})
	t.Run("password/requires_current_password_400", func(t *testing.T) {
		c.expect(400, "PUT", "/users/me/password", obj{"current_password": "salah-banget", "new_password": "brand-new-pass"})
	})
	t.Run("password/requires_min_8_400", func(t *testing.T) {
		c.expect(400, "PUT", "/users/me/password", obj{"current_password": "password123", "new_password": "short"})
	})
	t.Run("password/ok_signs_out_other_devices", func(t *testing.T) {
		other := e.client()
		other.expect(200, "POST", "/auth/login", obj{"email": "new@x.id", "password": "password123"})
		other.expect(200, "GET", "/auth/me", nil)

		c.expect(204, "PUT", "/users/me/password", obj{"current_password": "password123", "new_password": "brand-new-pass"})

		c.expect(200, "GET", "/auth/me", nil)     // this device stays signed in
		other.expect(401, "GET", "/auth/me", nil) // the other device is signed out
		e.client().expect(401, "POST", "/auth/login", obj{"email": "new@x.id", "password": "password123"})
		e.client().expect(200, "POST", "/auth/login", obj{"email": "new@x.id", "password": "brand-new-pass"})
	})
}

func TestProfileAvatar(t *testing.T) {
	e := newEnv(t, api.Options{})
	c := e.as("a@x.id", "customer")
	t.Run("avatar/requires_login_401", func(t *testing.T) {
		if code, _, _ := e.client().raw("GET", "/users/me/avatar", nil); code != 401 {
			t.Errorf("status = %d", code)
		}
	})
	t.Run("avatar/none_yet_404", func(t *testing.T) {
		if code, _, _ := c.raw("GET", "/users/me/avatar", nil); code != 404 {
			t.Errorf("status = %d", code)
		}
		if me := c.expect(200, "GET", "/auth/me", nil).(obj); me["avatar_url"] != "" {
			t.Errorf("avatar_url = %v", me["avatar_url"])
		}
	})
	t.Run("avatar/requires_image_content_400", func(t *testing.T) {
		if code, _, _ := c.raw("PUT", "/users/me/avatar", []byte("<script>alert(1)</script>")); code != 400 {
			t.Errorf("status = %d, want 400", code)
		}
	})
	t.Run("avatar/requires_max_512_KiB_400", func(t *testing.T) {
		if code, _, _ := c.raw("PUT", "/users/me/avatar", pngBytes(600*1024)); code != 400 {
			t.Errorf("status = %d, want 400", code)
		}
	})
	t.Run("avatar/ok_upload_then_download", func(t *testing.T) {
		img := pngBytes(200)
		code, _, body := c.raw("PUT", "/users/me/avatar", img)
		if code != 200 || !strings.Contains(string(body), "/users/me/avatar?v=1") {
			t.Fatalf("upload = %d %s", code, body)
		}
		code, hdr, got := c.raw("GET", "/users/me/avatar", nil)
		if code != 200 || hdr.Get("Content-Type") != "image/png" || !bytes.Equal(got, img) {
			t.Errorf("download = %d %s (%d bytes)", code, hdr.Get("Content-Type"), len(got))
		}
	})
	t.Run("avatar/is_private_to_its_owner", func(t *testing.T) {
		other := e.as("b@x.id", "customer")
		if code, _, _ := other.raw("GET", "/users/me/avatar", nil); code != 404 {
			t.Errorf("other user got status %d, want 404 (own avatar only)", code)
		}
	})
	t.Run("avatar/ok_delete", func(t *testing.T) {
		c.expect(200, "DELETE", "/users/me/avatar", nil)
		c.expect(404, "DELETE", "/users/me/avatar", nil)
		if code, _, _ := c.raw("GET", "/users/me/avatar", nil); code != 404 {
			t.Errorf("status = %d", code)
		}
	})
}
