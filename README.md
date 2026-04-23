# go-base (Auth-Only Service)

This repository now runs as an auth-only service.

## Exposed HTTP APIs

- `POST /api/auth/register-otp`
- `POST /api/auth/register`
- `POST /api/auth/login`
- `POST /api/auth/verify-otp`
- `POST /api/auth/set-password`
- `POST /api/auth/refresh-token`
- `POST /api/auth/logout`
- `POST /api/auth/logout-all`

## Local Run

1. Start dependencies and app:
   - `docker compose -f environment/docker-compose-dev.yaml up -d --build`
2. Service endpoint:
   - `http://localhost:8010`
3. Swagger:
   - `http://localhost:8010/swagger/index.html`

## Notes

- Non-auth HTTP APIs were removed from routing and wiring.
- API v1 compatibility routes were removed; only `/api/auth/*` is supported.
- Swagger docs are regenerated from current auth handlers only.
- This service can be used as a standalone identity/auth service in a microservice setup.
