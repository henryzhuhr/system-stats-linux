FROM node:24-alpine AS build

WORKDIR /app

COPY front/package.json front/package-lock.json ./
RUN npm ci
COPY front/ ./
RUN npm run build

FROM nginx/nginx-unprivileged:1.31-alpine

COPY LICENSE VERSION /
COPY --chmod=0644 front/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist/ /usr/share/nginx/html/

EXPOSE 8080
