FROM node:18-alpine AS build
WORKDIR /app
COPY package.json package-lock.json* yarn.lock* pnpm-lock.yaml* ./
RUN npm i
COPY . .
RUN npm run build

FROM node:18-alpine
WORKDIR /app
ENV NITRO_PORT=3000
ENV API_BASE=http://localhost:8080
COPY --from=build /app/.output ./.output
EXPOSE 3000
CMD ["node", ".output/server/index.mjs"]