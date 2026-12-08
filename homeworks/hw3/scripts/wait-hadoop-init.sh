#!/bin/sh
set -eu
ids=$(docker compose "$@" ps --all --quiet hadoop-init)
id=
for candidate in $ids; do
  oneoff=$(docker inspect --format '{{ index .Config.Labels "com.docker.compose.oneoff" }}' "$candidate")
  case "$oneoff" in [Tt][Rr][Uu][Ee]) continue ;; esac
  if [ -n "$id" ]; then
    echo 'hadoop-init: multiple regular containers in this Compose project' >&2
    exit 1
  fi
  id=$candidate
done
if [ -z "$id" ]; then
  echo 'hadoop-init: container not found in this Compose project' >&2
  exit 1
fi
status=$(docker wait "$id")
if [ "$status" != 0 ]; then
  echo "hadoop-init: container $id exited with status $status" >&2
  exit 1
fi
