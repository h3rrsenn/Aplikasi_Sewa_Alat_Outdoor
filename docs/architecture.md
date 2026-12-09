# Architecture: From Concepts to Code

```mermaid
flowchart LR
  Browser --> Next["Next.js (App Router, TS)<br/>presentation only"]
  Next -- "HTTP/JSON (rewrites /api/*)" --> API
  subgraph Go["Go service (chi)"]
    API["internal/api<br/>decode, validate, authn/authz"] --> Syncs["internal/syncs<br/>combine concepts"]
    API --> Concepts
    Syncs --> Concepts
    subgraph Concepts["internal/concepts (isolated packages)"]
      user; session; category; gear; rental; payment; review
    end
  end
  Concepts -- "pgx + sqlc" --> PG[(PostgreSQL)]
  Go -. "adapters (none yet)" .-> Ext["internal/integrations"]
```

## Rules enforced
- Concept packages never import each other, `syncs`, `api` or `integrations`
  (`golangci-lint` `depguard` rules in `backend/.golangci.yml`, run in CI).
- Concepts reference each other only by ID (e.g. `rentals.customer_id`, `rental_items.gear_id`).
- Syncs (traceability):

| Sync | Combines | Endpoint(s) |
|------|----------|-------------|
| Register / Login | user + session | `POST /auth/register`, `POST /auth/login` |
| Authenticate | session + user | every protected route (middleware) |
| Availability | gear + rental | `GET /gears/{id}/availability` |
| PlaceReservation (PlaceRental) | gear + rental | `POST /rentals` (dates, items, `pickup_time`, `notes`) |
| ChangeEmail | user + session | `PATCH /users/me/email` (success closes every session; the client must log in again) |
| CancelRental | rental + payment | `POST /rentals/{id}/cancel` |
| PickupRental | payment + rental | `POST /rentals/{id}/pickup` |
| PayRental | rental + payment (+ qris) | `POST /rentals/{id}/payment` (`qris` → pending payment with a QR payload) |
| ConfirmPayment | rental + payment | `POST /rentals/{id}/payment/confirm` (staff, QRIS only) |
| ExpireUnpaidReservations | rental + payment | background job every 5 min: cancels approved reservations unpaid after the payment window |
| PostReview | rental + user + review | `POST /gears/{id}/reviews` |
| DeleteReview | review (+ role) | `DELETE /reviews/{id}` |
| AddReviewImage | review (ownership) | `POST /reviews/{id}/images` (raw image, max 3 per review, ≤ 512 KiB) |
| DeleteReviewImage | review (+ role) | `DELETE /reviews/{id}/images/{imageId}` |

- Endpoints not in this table call exactly one concept action (see `openapi.yaml`).
- Payment is a sandbox record inside the `payment` concept, except QRIS: `internal/integrations/qris` is a pure
  payload builder (no network) that turns the shop's static QRIS into a dynamic QR for the exact amount.
  It is called from syncs only. Whether the money arrived is confirmed by staff (`ConfirmPayment`);
  automatic confirmation needs a payment provider (Midtrans, Xendit, …) and is not included.
