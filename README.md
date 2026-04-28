# Atlas Go Worker

External worker service for heavier backend tasks. The first module handles user CSV imports.

## Endpoints

- `GET /health`
- `POST /user-imports`

Laravel starts a user import by sending:

```json
{
  "import_id": 1,
  "file_path": "imports/users.csv",
  "tenant_id": 1
}
```

The worker downloads the CSV through Laravel's internal file endpoint, chunks rows, and reports progress through Laravel internal API callbacks.
