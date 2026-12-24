FROM python:3.14-alpine
COPY --from=ghcr.io/deltacorporate/braise:1 /braise /usr/local/bin/braise
RUN adduser -D app && mkdir -m 700 /var/cache/braise && chown app /var/cache/braise
WORKDIR /app
COPY examples/python/ .
USER app
ENV PYTHONDONTWRITEBYTECODE=1
# The usual command, with the launcher in front.
CMD ["braise", "run", "--", "python", "app.py"]
