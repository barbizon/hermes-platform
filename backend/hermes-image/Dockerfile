FROM python:3.11-slim

ENV DEBIAN_FRONTEND=noninteractive \
    PIP_DISABLE_PIP_VERSION_CHECK=1 \
    PIP_NO_CACHE_DIR=1 \
    PATH="/root/.local/bin:${PATH}"

RUN apt-get update \
 && apt-get install -y --no-install-recommends \
        bash curl ca-certificates git xz-utils \
 && rm -rf /var/lib/apt/lists/*

# Install Hermes from the official NousResearch installer.
# The installer drops a binary into /root/.local/bin (already on PATH).
RUN set -eux; \
    curl -fsSL https://raw.githubusercontent.com/NousResearch/hermes-agent/main/scripts/install.sh -o /tmp/hermes-install.sh; \
    bash /tmp/hermes-install.sh --skip-setup </dev/null; \
    rm -f /tmp/hermes-install.sh; \
    # The installer puts the launcher at /usr/local/lib/hermes-agent/hermes
    # but doesn't always symlink it into PATH when run as root in a slim
    # container. Do the symlink ourselves so `hermes` works in $PATH.
    if [ ! -x /usr/local/bin/hermes ] && [ -x /usr/local/lib/hermes-agent/hermes ]; then \
        ln -s /usr/local/lib/hermes-agent/hermes /usr/local/bin/hermes; \
    fi; \
    hermes --version || true

# Pre-build the dashboard web UI so `hermes dashboard --skip-build` starts
# fast (no npm install on first container boot).
RUN set -eux; \
    cd /usr/local/lib/hermes-agent/web; \
    npm install --no-audit --no-fund --silent; \
    npm run build --silent

# Entrypoint runs BOTH the gateway (Slack/etc.) and the dashboard web UI
# (with the in-browser chat tab via --tui). The dashboard listens on 9119.
COPY entrypoint.sh /usr/local/bin/hermes-entrypoint.sh
RUN chmod +x /usr/local/bin/hermes-entrypoint.sh

# /root/.hermes is bind-mounted from the host at runtime.
VOLUME ["/root/.hermes"]
EXPOSE 9119

ENTRYPOINT ["/usr/local/bin/hermes-entrypoint.sh"]
