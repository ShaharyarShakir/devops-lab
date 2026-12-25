FROM docker.io/library/python:3.14-alpine@sha256:9d944bbbe74e157fd2489f44c5217fdf29c5edde90a11f1a99626570ae0ce193
WORKDIR /app
COPY app.py .
USER nobody
CMD ["python", "-u", "app.py"]
