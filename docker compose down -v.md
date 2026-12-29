docker compose down -v
docker compose up --build // docker compose up --build -d

docker run --rm -v "%cd%:/src" -w /src sqlc/sqlc generate
go run github.com/a-h/templ/cmd/templ@v0.3.960 generate

docker run --rm -v "%cd%\tester:/t" curlimages/curl sh -c "tr -d '\r' < /t/cargar_productos.sh | sh"


docker run --rm -v "%cd%:/src" -w /src sqlc/sqlc generate
go run github.com/a-h/templ/cmd/templ@v0.3.960 generate
docker compose up --build -d