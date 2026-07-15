#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

echo "==> Mise à jour des index apt"
sudo apt-get update

echo "==> Installation Docker"
sudo apt-get install -y docker.io docker-compose-v2

echo "==> Ajout de l'utilisateur au groupe docker"
sudo usermod -aG docker "$USER"

echo "==> Démarrage du service Docker"
sudo systemctl enable --now docker

echo "==> Vérification Docker"
sudo docker info >/dev/null
sudo docker compose version

echo "==> Démarrage PostgreSQL (docker compose)"
sudo docker compose up -d

echo "==> Attente healthcheck PostgreSQL"
for i in {1..30}; do
  if sudo docker compose exec -T postgres pg_isready -U flowchestra -d flowchestra >/dev/null 2>&1; then
    echo "PostgreSQL prêt."
    break
  fi
  if [[ $i -eq 30 ]]; then
    echo "Timeout: PostgreSQL ne répond pas." >&2
    sudo docker compose logs postgres
    exit 1
  fi
  sleep 1
done

export DATABASE_URL="postgres://flowchestra:flowchestra@localhost:5432/flowchestra?sslmode=disable"

echo "==> Tests d'intégration repository"
go test -tags=integration -v -count=1 ./internal/auth/infrastructure/postgres/...

echo ""
echo "OK. Prochaines étapes :"
echo "  1. Déconnecte-toi / reconnecte-toi (groupe docker)"
echo "  2. docker compose up -d   (sans sudo après reconnexion)"
echo "  3. go run ./cmd/api"
