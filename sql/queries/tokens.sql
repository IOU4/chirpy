-- name: CreateRefreshToken :exec
INSERT INTO refresh_tokens (token, user_id, expires_at, revoked_at, created_at, updated_at)
VALUES (
  $1,
  $2,
  $3,
  null,
  now(),
  now()
);

-- name: RefreshTokenExists :one
select * from refresh_tokens where token = $1;

-- name: RevokeRereshToken :exec 
update refresh_tokens set revoked_at = now(), updated_at = now() where token = $1;
