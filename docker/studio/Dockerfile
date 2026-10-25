FROM docker.io/codercom/code-server:4.104.2

USER root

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
        util-linux \
    && pipx install --include-deps ansible \
    && pipx install ansible-lint \
    && rm -rf /var/lib/apt/lists/*

COPY entrypoint.sh /usr/local/bin/studio-entrypoint
RUN chmod 0755 /usr/local/bin/studio-entrypoint

WORKDIR /workspace

ENTRYPOINT ["/usr/local/bin/studio-entrypoint"]
