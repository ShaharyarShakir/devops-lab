FROM docker.io/library/ubuntu:24.04
ENV DEBIAN_FRONTEND=noninteractive
RUN apt-get update && apt-get install -y --no-install-recommends openssh-server python3 sudo ca-certificates && rm -rf /var/lib/apt/lists/* && mkdir -p /run/sshd /run/lab && useradd --create-home --shell /bin/bash learner && install -d -m 0700 -o learner -g learner /home/learner/.ssh && printf 'learner ALL=(ALL) NOPASSWD:ALL\n' > /etc/sudoers.d/learner && chmod 0440 /etc/sudoers.d/learner && printf '\nPermitRootLogin no\nPasswordAuthentication no\nPubkeyAuthentication yes\nAllowUsers learner\n' >> /etc/ssh/sshd_config
COPY entrypoint.sh /usr/local/bin/lab-entrypoint
RUN chmod 0755 /usr/local/bin/lab-entrypoint
EXPOSE 22
ENTRYPOINT ["/usr/local/bin/lab-entrypoint"]
