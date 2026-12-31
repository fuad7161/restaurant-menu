.PHONY: up down logs build run test fmt psql backup restore-check deploy loadtest create-admin geoip

# The laptop's Wi-Fi address, found fresh on every start, so QR codes keep working when the router gives a new IP.
LAN_IP := $(shell ip -4 route get 1.1.1.1 2>/dev/null | sed -n 's/.* src \([0-9.]*\).*/\1/p')

up:        ## start the app in Docker; QR codes point at this laptop's Wi-Fi address unless BASE_URL is set in .env
	@set -a; [ -f .env ] && . ./.env; set +a; \
	if [ -z "$$BASE_URL" ] && [ -n "$(LAN_IP)" ]; then export BASE_URL="http://$(LAN_IP):$${APP_PORT:-8081}"; fi; \
	echo "QR codes and phone address: $${BASE_URL:-http://localhost:$${APP_PORT:-8081}}"; \
	docker compose up --build -d

down:      ## stop the app (data lives online, nothing is lost)
	docker compose down

logs:      ## follow the app log
	docker compose logs -f app

build:     ## compile the binary to bin/bosho
	go build -o bin/bosho ./cmd/bosho

run:       ## run the app on the host, without Docker, against the online services in .env
	@set -a; [ -f .env ] && . ./.env; set +a; \
	if [ -z "$$BASE_URL" ] && [ -n "$(LAN_IP)" ]; then export BASE_URL="http://$(LAN_IP):$${APP_PORT:-8081}"; fi; \
	ADDR=":$${APP_PORT:-8081}" go run ./cmd/bosho

test:
	go vet ./... && go test ./...

fmt:
	gofmt -w cmd internal web

create-admin: ## add a platform admin, or set a new password for one: make create-admin EMAIL=you@example.com
	@set -a; [ -f .env ] && . ./.env; set +a; go run ./cmd/bosho create-admin "$(EMAIL)"

psql:      ## open a shell on the online database (needs psql installed)
	@set -a; . ./.env; set +a; psql "$$DATABASE_URL"

backup:    ## save the online database to backups/ and check the file (uses Docker when pg_dump is older than 17); run it nightly
	./scripts/backup.sh

restore-check: ## restore the newest backup into a throwaway local PostgreSQL in Docker and count the rows
	./scripts/restore-check.sh

deploy:    ## put the newest pushed commit on the live server (settings in ~/.config/bosho/deploy.env); asks first
	./scripts/deploy.sh

loadtest:  ## simulate a busy evening against a running app: make loadtest URL=http://localhost:8081
	go run ./cmd/loadtest -url $${URL:-http://localhost:8081}

geoip:     ## refresh the built-in IP-to-country database (DB-IP Lite, monthly, CC BY 4.0), then rebuild
	curl -fsSL "https://download.db-ip.com/free/dbip-country-lite-$$(date +%Y-%m).mmdb.gz" -o internal/geo/dbip-country-lite.mmdb.gz.new \
		&& mv internal/geo/dbip-country-lite.mmdb.gz.new internal/geo/dbip-country-lite.mmdb.gz && go test ./internal/geo/
