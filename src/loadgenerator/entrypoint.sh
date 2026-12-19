#!/bin/sh
# Lance le test de charge Locust contre le frontend.
# Script appelé en forme « exec » par le Dockerfile : exec remplace le shell
# par Locust, qui reçoit directement les signaux d'arrêt (SIGTERM) du conteneur.
set -e
exec locust --host="http://${FRONTEND_ADDR}" --headless -u "${USERS:-10}" -r "${RATE:-1}" 2>&1
