-- CONCURRENTLY can't run in a transaction, so this file must stay a single
-- statement.
DROP INDEX CONCURRENTLY IF EXISTS resume_points_wait_channel;
