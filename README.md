# InvoiceMini Backend

Go Gin API for the InvoiceMini frontend. It serves the JSON contracts used by `zedzerofreedomtime/InvoiceMini-fn`, persists data in PostgreSQL, and uses Redis for dashboard caching.

## Frontend Contract

The frontend reads `NEXT_PUBLIC_API_BASE_URL=http://localhost:3001` and calls:

- `POST /api/auth/login`
- `GET|POST /api/customers`, `GET|PUT|DELETE /api/customers/:id`
- `GET|POST /api/products`, `PUT|DELETE /api/products/:id`
- `GET /api/dashboard/summary`
- `GET|POST /api/quotations`, `GET /api/quotations/:id`
- `PUT /api/quotations/:id/status`
- `POST /api/quotations/:id/convert-to-invoice`
- `GET /api/quotations/:id/pdf`
- `GET /api/invoices`, `GET /api/invoices/:id`
- `PUT /api/invoices/:id/status`
- `POST /api/invoices/:id/pay`
- `GET /api/invoices/:id/pdf`
- `GET /api/receipts`, `GET /api/receipts/:id`, `GET /api/receipts/:id/pdf`
- `GET|PUT /api/settings/business`

## Run

```bash
docker compose up --build
```

The API listens on `http://localhost:3001`. On startup it runs migrations and seeds demo data.

Demo login:

```text
email: admin@invoicemini.local
password: password
```

For local development without Docker, install Go and run:

```bash
cp .env.example .env
go run ./cmd/api
```

## Notes

- Dashboard responses are cached in Redis for `CACHE_TTL` and invalidated after document/customer mutations.
- PDF endpoints return a lightweight generated PDF so the frontend `window.open()` flow works immediately.
- `AUTO_MIGRATE=true` is convenient for development. Disable it in stricter deployments and run SQL migrations separately.

