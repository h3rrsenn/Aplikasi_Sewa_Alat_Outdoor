# Permission Table (role × action)

Authorization is enforced in the Go API: route-level by `requireRole` middleware, and
ownership rules (✓* = own data only) inside the syncs layer. Hiding buttons in Next.js is UX only.

| Action (endpoint)                          | Anonymous | Customer | Staff | Admin |
|--------------------------------------------|:--:|:--:|:--:|:--:|
| Register / login / logout                  | ✓ | ✓ | ✓ | ✓ |
| Browse categories, gear, availability, reviews | ✓ | ✓ | ✓ | ✓ |
| View / update own profile (name)           | ✗ | ✓ | ✓ | ✓ |
| Change own email / password (needs current password) | ✗ | ✓ | ✓ | ✓ |
| Upload / view / remove own profile picture | ✗ | ✓ | ✓ | ✓ |
| Create / update category                   | ✗ | ✗ | ✓ | ✓ |
| Delete category                            | ✗ | ✗ | ✗ | ✓ |
| Create / update gear                       | ✗ | ✗ | ✓ | ✓ |
| Upload / replace / remove a gear photo (active gear) | ✗ | ✗ | ✓ | ✓ |
| View a gear photo (`GET /gears/{id}/image`) | ✓ | ✓ | ✓ | ✓ |
| Archive (delete) gear                      | ✗ | ✗ | ✗ | ✓ |
| View archived gear (management list)       | ✗ | ✗ | ✓ | ✓ |
| Restore archived gear                      | ✗ | ✗ | ✗ | ✓ |
| Place a rental / reservation (pickup time, note) | ✗ | ✓ | ✗ | ✗ |
| List rentals                               | ✗ | ✓* | ✓ (all) | ✓ (all) |
| View a rental / its payment                | ✗ | ✓* | ✓ | ✓ |
| Cancel a rental (pending/approved)         | ✗ | ✓* | ✓ | ✓ |
| Approve / reject a rental                  | ✗ | ✗ | ✓ | ✓ |
| Mark picked up (requires paid payment)     | ✗ | ✗ | ✓ | ✓ |
| Mark returned                              | ✗ | ✗ | ✓ | ✓ |
| Pay for a rental (incl. QRIS)              | ✗ | ✓* | ✗ | ✗ |
| Confirm a QRIS payment (money received)    | ✗ | ✗ | ✓ | ✓ |
| Post a review (only after returning that gear) | ✗ | ✓ | ✗ | ✗ |
| Delete a review                            | ✗ | ✓* | ✗ | ✓ (any) |
| Add photos to a review (max 3)             | ✗ | ✓* | ✗ | ✗ |
| Delete a review photo                      | ✗ | ✓* | ✗ | ✓ (any) |
| View review photos                         | ✓ | ✓ | ✓ | ✓ |
| List users (read only; roles are changed in the database) | ✗ | ✗ | ✗ | ✓ |

✓* = only for resources the user owns.
