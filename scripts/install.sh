#!/bin/sh
set -eu
exec sh "$(dirname "$0")/../plugins/synod/install.sh"
