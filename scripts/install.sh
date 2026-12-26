#!/bin/sh
set -eu
cd "$(dirname "$0")"
if [ ! -f .env ] || [ ! -f .env.migrate ]; then
  echo 'Prepare .env and .env.migrate using docs/phase-3.md first.' >&2
  exit 1
fi
./mahi-go-crm db:check
./mahi-go-crm migrate --env=.env.migrate
./mahi-go-crm seed
if [ "$#" -eq 1 ]; then
  ./mahi-go-crm admin:create "$1"
fi
echo "Ready. Run ./mahi-go-crm to start."
