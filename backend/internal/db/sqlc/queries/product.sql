-- name: ProductSnapshot :one
-- One consistent snapshot. Accepting a hug is only possible within 24h,
-- so an extra day on the indexed creation timestamp covers late accepts.
WITH recent AS (
    SELECT giver_id, receiver_id, created_at, accepted_at, status
    FROM hugs WHERE created_at >= now() - interval '936 hours'
), activity AS (
    SELECT giver_id AS uid, created_at AS at_time FROM recent
    UNION ALL
    SELECT receiver_id, accepted_at FROM recent WHERE status = 'completed' AND accepted_at IS NOT NULL
), people AS (
    SELECT a.uid, max(a.at_time) AS last_seen,
        bool_or(a.at_time >= u.created_at AND a.at_time < u.created_at + interval '24 hours') AS activated,
        bool_or(a.at_time >= u.created_at + interval '24 hours' AND a.at_time < u.created_at + interval '48 hours') AS d1,
        bool_or(a.at_time >= u.created_at + interval '168 hours' AND a.at_time < u.created_at + interval '192 hours') AS d7,
        bool_or(a.at_time >= u.created_at + interval '720 hours' AND a.at_time < u.created_at + interval '744 hours') AS d30
    FROM activity a JOIN users u ON a.uid = u.id GROUP BY a.uid
), audience AS (
    SELECT count(*) AS accounts,
        count(*) FILTER (WHERE u.created_at >= now() - interval '24 hours') AS registrations,
        count(*) FILTER (WHERE p.last_seen >= now() - interval '24 hours') AS dau,
        count(*) FILTER (WHERE p.last_seen >= now() - interval '168 hours') AS wau,
        count(*) FILTER (WHERE p.last_seen >= now() - interval '720 hours') AS mau,
        count(*) FILTER (WHERE u.hug_slots > 1) AS upgraded,
        count(*) FILTER (WHERE u.promoted_until > now()) AS vip,
        count(*) FILTER (WHERE u.created_at > now()-interval '192 hours' AND u.created_at <= now()-interval '24 hours') AS base0,
        count(*) FILTER (WHERE u.created_at > now()-interval '192 hours' AND u.created_at <= now()-interval '24 hours' AND p.activated) AS active0,
        count(*) FILTER (WHERE u.created_at > now()-interval '216 hours' AND u.created_at <= now()-interval '48 hours') AS base1,
        count(*) FILTER (WHERE u.created_at > now()-interval '216 hours' AND u.created_at <= now()-interval '48 hours' AND p.d1) AS active1,
        count(*) FILTER (WHERE u.created_at > now()-interval '360 hours' AND u.created_at <= now()-interval '192 hours') AS base7,
        count(*) FILTER (WHERE u.created_at > now()-interval '360 hours' AND u.created_at <= now()-interval '192 hours' AND p.d7) AS active7,
        count(*) FILTER (WHERE u.created_at > now()-interval '912 hours' AND u.created_at <= now()-interval '744 hours') AS base30,
        count(*) FILTER (WHERE u.created_at > now()-interval '912 hours' AND u.created_at <= now()-interval '744 hours' AND p.d30) AS active30
    FROM users u LEFT JOIN people p ON p.uid = u.id
), flow AS (
    SELECT count(*) FILTER (WHERE created_at >= now()-interval '24 hours') AS sent,
        count(*) FILTER (WHERE status='completed' AND accepted_at >= now()-interval '24 hours') AS accepted,
        count(*) FILTER (WHERE status='pending' AND created_at > now()-interval '24 hours') AS pending,
        count(*) FILTER (WHERE created_at <= now()-interval '24 hours') AS mature,
        count(*) FILTER (WHERE created_at <= now()-interval '24 hours' AND status='completed') AS converted,
        coalesce(percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM accepted_at-created_at))
            FILTER (WHERE status='completed' AND accepted_at >= now()-interval '24 hours'), 0)::float8 AS median
    FROM recent WHERE created_at >= now()-interval '192 hours'
)
SELECT audience.*, flow.*, (SELECT coalesce(sum(amount),0) FROM balances)::bigint AS coins
FROM audience CROSS JOIN flow;
