FROM python:3.13-slim

USER root
RUN apt-get update \
    && apt-get install -y --no-install-recommends bash ca-certificates curl git \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --gid 1000 agent \
    && useradd --uid 1000 --gid 1000 --create-home --shell /bin/bash agent \
    && mkdir -p /home/agent/workspace \
    && chown -R agent:agent /home/agent

WORKDIR /app
COPY claude_agent_loop.py /app/claude_agent_loop.py
# Kit builds may go through the sandbox proxy CA; trust host stores + PyPI hosts.
ENV SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt \
    CURL_CA_BUNDLE=/etc/ssl/certs/ca-certificates.crt \
    REQUESTS_CA_BUNDLE=/etc/ssl/certs/ca-certificates.crt \
    PIP_TRUSTED_HOST="pypi.org files.pythonhosted.org pypi.python.org"
RUN pip install --no-cache-dir anthropic \
    && chown -R agent:agent /app

USER agent
ENV HOME=/home/agent \
    PATH="/home/agent/.local/bin:${PATH}"
WORKDIR /home/agent/workspace
ENTRYPOINT ["python", "/app/claude_agent_loop.py"]
CMD []
