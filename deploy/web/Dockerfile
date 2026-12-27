# The web app for production: the built site, served by nginx.
# Built from the project root:  docker build -f deploy/web/Dockerfile .
FROM node:26-alpine AS build
WORKDIR /app/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-fund --no-audit
COPY web .
COPY content ../content
COPY projects ../projects
RUN npm run build

FROM nginx:1.30.9-alpine
# nginx runs as an ordinary user, and writes only to /tmp.
RUN sed -i -E '/^user /d; s,^pid .*,pid /tmp/nginx.pid;,' /etc/nginx/nginx.conf
COPY deploy/web/nginx.conf /etc/nginx/conf.d/default.conf
COPY deploy/web/security-headers.conf /etc/nginx/security-headers.conf
COPY --from=build /app/web/dist /usr/share/nginx/html
USER nginx
EXPOSE 8080
CMD ["nginx", "-g", "daemon off;"]
