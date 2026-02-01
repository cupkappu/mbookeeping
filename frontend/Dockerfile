FROM node:20-alpine

WORKDIR /app

COPY package.json package-lock.json ./
RUN npm install --include=dev

COPY . .

EXPOSE 3000

CMD ["node", "node_modules/next/dist/bin/next", "dev"]
