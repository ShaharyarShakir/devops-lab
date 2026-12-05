FROM docker.io/library/ubuntu:24.04

ENV DEBIAN_FRONTEND=noninteractive \
    PIPX_HOME=/opt/pipx \
    PIPX_BIN_DIR=/usr/local/bin

RUN apt-get update \
    && apt-get install -y --no-install-recommends \
       python3 python3-pip python3-venv pipx \
       openssh-client openssh-server git ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && pipx install --include-deps ansible \
    && if ! getent passwd learner >/dev/null; then \
        if getent passwd 1000 >/dev/null; then \
            useradd --create-home --shell /bin/bash learner; \
        else \
            useradd --create-home --uid 1000 --shell /bin/bash learner; \
        fi; \
    fi \
    && install -d -m 0700 -o learner -g learner /home/learner/.ssh \
    && printf '\nPermitRootLogin no\nPasswordAuthentication no\nPubkeyAuthentication yes\nAllowUsers learner\n' >> /etc/ssh/sshd_config

COPY entrypoint.sh /usr/local/bin/control-entrypoint

RUN chmod 0755 /usr/local/bin/control-entrypoint

WORKDIR /workspace

EXPOSE 22
