# Weekly log

| Date | Decision / change | Reason |
|------|-------------------|--------|
| 2026-11-24 | Project SewaGear scaffolded (Go + Next.js). Added `gear_name` to `rental_items` and `author_name` to `reviews` vs. B7 ERD | Snapshot data so rentals/reviews stay readable without cross-concept joins. **Update the B7 ERD accordingly.** |
| 2026-11-25 | Added `avatars` table + `users.avatar_version`; profile email/password change; profile pictures stored in PostgreSQL | Users can customise their profile without object storage (C1.1 needs approval). **Update the B7 ERD.** |
| 2026-11-24 | No advanced integrations (C1.1) | Payment is a sandbox record; core journey independent of external services |
