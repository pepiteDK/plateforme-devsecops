# Copyright 2020 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#      http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# Define a default value so it's not empty if the builder fails to provide it
ARG BUILDPLATFORM=linux/amd64

FROM --platform=$BUILDPLATFORM python:3.14.7-alpine@sha256:05b2b8b732ecd268fee8727a369f936f022d1321b59befd13c30ede22769dcdc AS base

FROM base AS builder

ENV PYTHONDONTWRITEBYTECODE=1
ENV PYTHONUNBUFFERED=1

RUN apk update \
    && apk add --no-cache g++ linux-headers \
    && rm -rf /var/cache/apk/*

# get packages
COPY requirements.txt .
RUN pip install -r requirements.txt

FROM base

ENV PYTHONDONTWRITEBYTECODE=1
ENV PYTHONUNBUFFERED=1

# Securite (Trivy, seuil CVSS) : mise a jour des paquets du systeme Alpine de base
# (busybox, openssl, musl, zlib, sqlite...) vers leurs versions corrigees.
RUN apk upgrade --no-cache \
    && apk add --no-cache libstdc++

# get packages
WORKDIR /recommendationservice

# Grab packages from builder
COPY --from=builder /usr/local/lib/python3.14/ /usr/local/lib/python3.14/

# Add the application (copie explicite des seuls fichiers necessaires)
COPY recommendation_server.py client.py logger.py demo_pb2.py demo_pb2_grpc.py ./

# set listen port
ENV PORT="8080"
# Securite (Trivy, CVE-2026-144304) : pip ne sert qu'a l'installation et embarque sa
# propre copie, ancienne, de certifi. Il est retire de l'image finale.
RUN python -m pip uninstall -y pip

# Execution sans privileges root (meme UID que le securityContext Kubernetes)
USER 1000

EXPOSE 8080

ENTRYPOINT ["python", "recommendation_server.py"]
