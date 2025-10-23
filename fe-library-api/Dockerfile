FROM node:22.16.0-alpine3.22 AS build
WORKDIR /app
COPY package*.json .
RUN npm i
COPY . .
RUN npm run build

FROM nginx:1.28.0-bookworm-perl AS prod
COPY nginx.conf /etc/nginx/nginx.conf
COPY --from=build /app/dist /usr/share/nginx/www
EXPOSE 80
CMD ["nginx", "-g", "daemon off;"]
