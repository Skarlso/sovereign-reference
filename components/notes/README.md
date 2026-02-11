# Sovereign Notes

A simple notes application with PostgreSQL backend.

## API Endpoints

- `GET /healthz` — liveness probe
- `GET /readyz` — readiness probe (checks DB connection)
- `GET /notes` — list all notes
- `POST /notes` — create a note (JSON body: `{"content": "note text"}`)
- `GET /notes/{id}` — get a specific note
- `DELETE /notes/{id}` — delete a note
- `GET /` — simple HTML UI

## Configuration

Set these environment variables:

- `POSTGRES_USER` — PostgreSQL username
- `POSTGRES_PASSWORD` — PostgreSQL password
- `POSTGRES_DB` — PostgreSQL database name
- `POSTGRES_HOST` — PostgreSQL host (default: localhost)
- `PORT` — HTTP port (default: 8080)

## Local Development

```bash
# Start PostgreSQL (assuming Docker)
docker run --name postgres -e POSTGRES_USER=notes -e POSTGRES_PASSWORD=notespass -e POSTGRES_DB=notesdb -p 5432:5432 -d postgres:15

# Run the application
export POSTGRES_USER=notes
export POSTGRES_PASSWORD=notespass
export POSTGRES_DB=notesdb
export POSTGRES_HOST=localhost
go run main.go
```

## Docker Build

```bash
docker build -t sovereign-notes:latest .
```

## Helm Deployment

```bash
# Install the application
helm install sovereign-notes ./helm/sovereign-notes

# Upgrade
helm upgrade sovereign-notes ./helm/sovereign-notes

# Uninstall
helm uninstall sovereign-notes
```

### Customizing Helm Values

Edit `helm/sovereign-notes/values.yaml` or use `--set`:

```bash
helm install sovereign-notes ./helm/sovereign-notes \
  --set postgres.host=my-postgres \
  --set postgres.user=myuser \
  --set postgres.password=mypass
```
