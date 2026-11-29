# Auth service

The service exposes `POST /auth/login`, `POST /auth/refresh`, and `POST /auth/logout` on its internal HTTP listener. The API Gateway exposes those routes under `/api/auth/`.

Login accepts `{"email":"...","password":"..."}` and sets HttpOnly `access_token` (15 minutes) and `refresh_token` (7 days) cookies. Refresh issues a new access cookie. Logout deletes the stored refresh token and expires both cookies.

User identity and password hash lookups use the User service gRPC listener at `USER_GRPC_ADDRESS`. Auth stores only a SHA-256 hash of each opaque refresh token in `auth-db`. Apply `migrations/001_init.sql` when initializing the database; Docker Compose mounts it into the Postgres initialization directory.

Set `JWT_SECRET` to a random value of at least 32 bytes. Set `COOKIE_SECURE=true` when serving over HTTPS.
