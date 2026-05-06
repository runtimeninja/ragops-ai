BEGIN;

DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS tenants;
DROP FUNCTION IF EXISTS set_updated_at();

-- Extensions left in place: dropping them risks breaking unrelated objects
-- in databases shared with other apps. Drop manually if needed.

COMMIT;
