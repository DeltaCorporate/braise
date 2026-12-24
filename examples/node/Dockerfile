FROM node:24-slim
COPY --from=ghcr.io/deltacorporate/braise:1 /braise /usr/local/bin/braise
RUN mkdir -m 700 /var/cache/braise && chown node /var/cache/braise
WORKDIR /app
COPY node/index.js braise-hot.js
COPY examples/node/app.mjs .
USER node
# The usual command, with the launcher in front.
CMD ["braise", "run", "--", "node", "app.mjs"]
