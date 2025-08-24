#!/bin/bash

set -e

TOOL_NAME="${1}"
ARCHIVE_URL="${2}"

if [[ -z "$TOOL_NAME" ]]; then
    echo "Usage: $0 <tool-name> [archive-url]"
    echo "Example: $0 paperlog"
    echo "Example: $0 slack https://github.com/peteretelej/tools/releases/latest/download/tools_linux_amd64.tar.gz"
    exit 1
fi

if [[ -z "$ARCHIVE_URL" ]]; then
    OS=$(uname -s | tr '[:upper:]' '[:lower:]')
    ARCH=$(uname -m)
    
    case $ARCH in
        x86_64) ARCH="amd64" ;;
        aarch64) ARCH="arm64" ;;
        arm64) ARCH="arm64" ;;
    esac
    
    ARCHIVE_URL="https://github.com/peteretelej/tools/releases/latest/download/tools_${OS}_${ARCH}.tar.gz"
fi

echo "Extracting $TOOL_NAME from $ARCHIVE_URL"

curl -L "$ARCHIVE_URL" | tar xz --wildcards "*/$TOOL_NAME" --strip-components=1

if [[ -f "$TOOL_NAME" ]]; then
    chmod +x "$TOOL_NAME"
    echo "Successfully extracted $TOOL_NAME"
    echo "Run ./$TOOL_NAME --help for usage"
else
    echo "Failed to extract $TOOL_NAME"
    exit 1
fi