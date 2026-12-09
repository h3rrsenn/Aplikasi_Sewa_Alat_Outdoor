# ERD (matches `backend/migrations`)

```mermaid
erDiagram
  USERS ||--o{ SESSIONS : "has (user)"
  USERS ||--o{ RENTALS : "rents (customer_id)"
  USERS ||--o{ REVIEWS : "writes"
  CATEGORIES ||--o{ GEARS : "groups (one-to-many)"
  RENTALS ||--|{ RENTAL_ITEMS : contains
  GEARS ||--o{ RENTAL_ITEMS : "rented as (many-to-many via rental_items)"
  RENTALS ||--o| PAYMENTS : "paid by"
  GEARS ||--o{ REVIEWS : "reviewed in"
  USERS ||--o| AVATARS : "has picture"
  REVIEWS ||--o{ REVIEW_IMAGES : "has photos (max 3)"
  USERS { bigint id PK  text email UK  text name  text password_hash  text role  bigint avatar_version }
  AVATARS { bigint user_id PK,FK  text content_type  bytea data  timestamptz updated_at }
  SESSIONS { text token_hash PK  bigint user_id FK  timestamptz expires_at }
  CATEGORIES { bigint id PK  text name UK  text description }
  GEARS { bigint id PK  bigint category_id FK  text name  bigint daily_price  bigint stock  bool active }
  RENTALS { bigint id PK  bigint customer_id FK  date start_date  date end_date  text status  bigint total_price  text pickup_time  text notes  timestamptz status_changed_at }
  RENTAL_ITEMS { bigint rental_id PK,FK  bigint gear_id PK,FK  text gear_name  bigint quantity  bigint unit_price }
  PAYMENTS { bigint id PK  bigint rental_id FK,UK  bigint amount  text method  text status  text qris_payload }
  REVIEWS { bigint id PK  bigint gear_id FK  bigint user_id FK  bigint rating  text comment }
  REVIEW_IMAGES { bigint id PK  bigint review_id FK  bigint position  text content_type  bytea data  timestamptz created_at }
```

## Data dictionary (table → owning concept)
| Table | Concept | Notes |
|-------|---------|-------|
| users | user | `role` ∈ admin, staff, customer; password is an argon2id hash; `avatar_version` is the cache-buster (0 = no picture) |
| avatars | user | optional profile picture (JPEG/PNG/WebP ≤ 512 KiB) stored as `bytea`, one per user |
| sessions | session | stores SHA-256 of the cookie token, never the token |
| categories | category | |
| gears | gear | `daily_price` in IDR; soft delete via `active`; `image_version` = 0 without a photo, grows on every upload (cache buster) |
| gear_images | gear | one photo per gear (`PK gear_id`, `ON DELETE CASCADE`); JPEG/PNG/WebP ≤ 512 KiB, stored as `bytea` like avatars |
| rentals | rental | status: pending → approved → picked_up → returned (or rejected/cancelled). Reservation details: `pickup_time` (HH:MM, 08:00–17:00), `notes` (≤ 300 chars), `status_changed_at` (start of the payment window once approved) |
| rental_items | rental | many-to-many rentals↔gears; price and name snapshotted |
| payments | payment | one per rental (`UNIQUE rental_id`); status pending/paid/refunded; `method` ∈ transfer, ewallet, cash, qris; `qris_payload` holds the dynamic QRIS string (qris only) |
| reviews | review | `UNIQUE (gear_id, user_id)`; rating 1–5 |
| review_images | review | optional review photos (max 3 per review, `UNIQUE (review_id, position)`, JPEG/PNG/WebP ≤ 512 KiB as `bytea`, `ON DELETE CASCADE`) (`migrations/00011_review_images.sql`) |

11 tables · 1:N (categories→gears, users→rentals, …) · M:N (rentals↔gears via rental_items).
