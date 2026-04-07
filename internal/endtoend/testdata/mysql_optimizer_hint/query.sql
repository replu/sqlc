-- name: GetByIDInline :one
SELECT /*+ MAX_EXECUTION_TIME(1000) */ id, value FROM t1 WHERE id = ?;

-- name: GetByIDMultiline :one
SELECT
/*+ MAX_EXECUTION_TIME(1000) */
id, value FROM t1 WHERE id = ?;
