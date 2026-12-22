dev:
	@air

up:
	@docker compose -f docker-compose.dev.yml exec go goose up

down:
	@goose down