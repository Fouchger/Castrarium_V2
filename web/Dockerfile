# syntax=docker/dockerfile:1

FROM node:24-alpine AS dev
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm install
COPY . .
EXPOSE 5173
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]

FROM dev AS build
RUN npm run build

# Unprivileged nginx: runs as a non-root user and listens on an
# unprivileged port (6969).
FROM nginxinc/nginx-unprivileged:1.29-alpine AS production
USER root
RUN apk upgrade --no-cache
USER 101
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 6969
