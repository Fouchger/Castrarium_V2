# syntax=docker/dockerfile:1

FROM node:latest AS dev
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm install
COPY . .
EXPOSE 5173
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]

FROM dev AS build
RUN npm run build

FROM nginx:latest AS production
# WEB_PORT/API_PORT are required env vars at container start - nginx.conf.template
# is rendered by the base image's built-in envsubst-on-templates entrypoint step.
# No fixed EXPOSE here since the actual port is only known at runtime.
COPY nginx.conf.template /etc/nginx/templates/default.conf.template
COPY --from=build /app/dist /usr/share/nginx/html
