#!/bin/sh

if [ -z "$1" ]; then
  echo "Available tools:"
  ls -1 /usr/local/bin/ | grep -v entrypoint.sh | sort
  exit 1
fi

TOOL="$1"
shift

if [ -x "/usr/local/bin/$TOOL" ]; then
  exec "/usr/local/bin/$TOOL" "$@"
else
  echo "Tool '$TOOL' not found. Available tools:"
  ls -1 /usr/local/bin/ | grep -v entrypoint.sh | sort
  exit 1
fi