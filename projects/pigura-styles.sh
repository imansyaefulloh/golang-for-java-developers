#!/usr/bin/env bash
# Creates the styles of Pigura with the program in its Dockerfile, so that nothing must be installed.
set -euo pipefail
cd "$(dirname "$0")/pigura"
docker build -q --target styles -t pigura-styles . >/dev/null
docker run --rm pigura-styles cat app.css > static/files/app.css
echo "wrote pigura/static/files/app.css"
