docker-compose down
docker-compose build
docker-compose up -d

docker-compose up --build

# Stop and remove old containers/volumes (if any)
docker-compose down -v

# Start everything (migrations run automatically)
docker-compose up -d

# Check logs
docker-compose logs migrate   # should show migration success
docker-compose logs app       # should show "Successfully connected

docker compose down && ./run.sh && docker exec -it gate_entry_db psql -U admin -d gate_entry_db

go mod tidy

swag init -g cmd/api/main.go

docker-compose down & swag init -g cmd/api/main.go & docker compose up --build 