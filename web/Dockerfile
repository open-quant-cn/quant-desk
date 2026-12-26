FROM node:24-bookworm AS builder
WORKDIR /app
RUN npm install -g pnpm@12.23.0
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY server/package.json ./server/
COPY web/package.json ./web/
# The workspace prepare script installs Git hooks, which are not used in the image.
RUN --mount=type=cache,target=/pnpm-store \
    pnpm install --frozen-lockfile --ignore-scripts --store-dir /pnpm-store
COPY web/ ./web/
RUN pnpm --filter @quant-desk/web build

FROM nginx:alpine
COPY web/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/web/dist/ /usr/share/nginx/html/
EXPOSE 80
