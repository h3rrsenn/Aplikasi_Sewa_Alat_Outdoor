FROM node:22-alpine AS build
WORKDIR /app
# API_URL is baked into the /api rewrite at build time.
ARG API_URL=http://localhost:8080
ENV API_URL=$API_URL
COPY package*.json ./
RUN if [ -f package-lock.json ]; then npm ci; else npm install; fi
COPY . .
RUN npm run build

FROM node:22-alpine
WORKDIR /app
ENV NODE_ENV=production PORT=3000 HOSTNAME=0.0.0.0
ARG API_URL=http://localhost:8080
ENV API_URL=$API_URL
COPY --from=build /app/.next/standalone ./
COPY --from=build /app/.next/static ./.next/static
USER node
EXPOSE 3000
CMD ["node", "server.js"]
