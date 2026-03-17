.PHONY: dev-backend dev-frontend dev build-backend install

dev-backend:
	cd backend && go run ./cmd/server

dev-frontend:
	cd frontend && npm run dev

dev:
	$(MAKE) -j2 dev-backend dev-frontend

build-backend:
	cd backend && go build -o bin/server ./cmd/server

install:
	cd frontend && npm install
