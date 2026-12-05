
FROM docker.io/library/ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive \
    PIPX_HOME=/opt/pipx \
    PIPX_BIN_DIR=/usr/local/bin

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
        python3 \
        python3-pip \
        python3-venv \
        pipx \
        openssh-client \
        git \
        ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && pipx install --include-deps ansible \
    && pipx install ansible-lint

WORKDIR /workspace

ENTRYPOINT ["ansible"]
