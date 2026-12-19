# syntax=docker/dockerfile:1
# nginx-unprivileged runs as a non-root user (uid 101) and listens on 8080.
FROM nginxinc/nginx-unprivileged:1.31-alpine
# Base images lag behind Alpine's security fixes; pull them in at build time.
USER root
RUN apk upgrade --no-cache
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY index.html /usr/share/nginx/html/
USER 101
EXPOSE 8080
