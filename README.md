# Sistemas-de-Logs

Sistema simples de logs com Go, PostgreSQL, HTML, CSS e JavaScript.

## Funcionalidades

- Dashboard
- Criar logs
- Listar logs
- Pesquisar logs
- Excluir logs
- API REST
- PostgreSQL

## Executar

```bash
go mod tidy
sudo -u postgres createdb logapi
sudo -u postgres psql -d logapi -f database/schema.sql
DB_HOST=localhost DB_PORT=5432 DB_USER=postgres DB_PASSWORD=postgres DB_NAME=logapi go run .
```

Acesse:

```text
http://localhost:8080
```

## API

- POST `/logs`
- GET `/logs`
- GET `/logs/{id}`
- DELETE `/logs/{id}`
