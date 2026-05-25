FROM nginx:1.25-alpine

RUN apk add --no-cache openssl && \
    mkdir -p /etc/nginx/certs && \
    openssl req -x509 -nodes -days 3650 -newkey rsa:2048 \
      -keyout /etc/nginx/certs/privkey.pem \
      -out  /etc/nginx/certs/fullchain.pem \
      -subj "/C=BD/ST=Dhaka/O=LawBoxBD/CN=localhost" \
      2>/dev/null
