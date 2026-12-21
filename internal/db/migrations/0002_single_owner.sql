-- At most one instance owner, even under concurrent first-user bootstraps
-- (#255). Skipped (with a notice) on databases that already hold several
-- owners from before this guard existed, so startup never fails on them.
DO $$
BEGIN
	CREATE UNIQUE INDEX IF NOT EXISTS users_single_owner ON users (is_owner) WHERE is_owner;
EXCEPTION WHEN unique_violation THEN
	RAISE NOTICE 'users_single_owner not created: multiple owners already exist';
END
$$;
