#!/bin/sh
# Starts the image, waits for the sim and has it work out one spec of an example character.
set -eu
image="$1"
docker run -d --name smoke -p 3345:3345 "$image" >/dev/null
trap 'docker logs smoke; docker rm -f smoke >/dev/null' EXIT
for _ in $(seq 60); do
  curl -fsS localhost:3345/api/status 2>/dev/null | grep -q '"ready":true' && break
  sleep 2
done
curl -fsS localhost:3345/api/status
job=$(curl -fsS localhost:3345/api/examples | jq '{export: .Magier, fast: true, profiles: ["fire"]}' | curl -fsS -H 'Content-Type: application/json' -d @- localhost:3345/api/jobs | jq -r .id)
for _ in $(seq 120); do
  result=$(curl -fsS "localhost:3345/api/jobs/$job")
  case $(echo "$result" | jq -r .state) in done | error) break ;; esac
  sleep 2
done
echo "$result" | jq '{state, error, seconds, profiles: [.profiles[] | {name, dps, seconds}]}'
echo "$result" | jq -e '.state == "done" and .profiles[0].dps > 500' >/dev/null
docker exec smoke simline -health
