#!/bin/sh
# Starts the image, waits for the sim and has it work out one spec of an example character.
set -eu
image="$1"
result=$(mktemp)
docker run -d --name smoke -e SIMLINE_SIMS=2 -p 3345:3345 "$image" >/dev/null
trap 'docker logs smoke; docker rm -f smoke >/dev/null' EXIT
for _ in $(seq 60); do
  curl -fsS localhost:3345/api/status 2>/dev/null | grep -q '"ready":true' && break
  sleep 2
done
curl -fsS localhost:3345/api/status
job=$(curl -fsS localhost:3345/api/examples | jq '{export: .Magier, fast: true, profiles: ["fire", "ffb", "arcane"]}' | curl -fsS -H 'Content-Type: application/json' -d @- localhost:3345/api/jobs | jq -r .id)
for _ in $(seq 120); do
  curl -fsS "localhost:3345/api/jobs/$job" > "$result"
  case $(jq -r .state "$result") in done | error) break ;; esac
  sleep 2
done
jq '{state, error, seconds, profiles: [.profiles[] | {name, dps, seconds}]}' "$result"
jq -e '.state == "done" and (.profiles | length) == 3 and all(.profiles[]; .dps > 500)' "$result" >/dev/null
docker exec smoke simline -health
