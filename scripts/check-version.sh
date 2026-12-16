#!/usr/bin/env bash
if [[ ! ${1:-} =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]; then
    echo "Expected vMAJOR.MINOR.PATCH" >&2
    exit 1
fi
