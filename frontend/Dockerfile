# Development image: run Vite dev server so the app can be edited with hot reload.
FROM node:20-alpine

WORKDIR /app

# Copy package files
COPY package.json package-lock.json* ./

# Install dependencies
RUN npm ci 2>/dev/null || npm install

# Copy source (will be overridden by volume mount in compose)
COPY . .

# Expose Vite dev server port
EXPOSE 5176

# Vite must listen on 0.0.0.0 inside the container.
# When source is volume-mounted, ensure deps are installed (node_modules volume preserves them).
ENV NODE_ENV=development
CMD ["sh", "-c", "npm install && npm run dev -- --host 0.0.0.0 --port 5176"]
