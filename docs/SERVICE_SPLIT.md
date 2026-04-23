# Auth Service Guide

This project is configured as an auth-only service.

## Exposed routes

This service exposes auth routes:

- `/api/auth/*`

Non-auth routes are not registered by the router.

## Local run (current dev compose)

- Auth service: `http://localhost:8010`

Use:

1. Start stack in this repo (`environment/docker-compose-dev.yaml`).
2. Verify auth endpoints respond on `/api/auth/*`.
3. Verify non-auth endpoints are not available.
