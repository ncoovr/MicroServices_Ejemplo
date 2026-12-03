FROM node:22-slim
WORKDIR /app
COPY package.json .
RUN npm install --omit=dev
COPY index.js .
RUN mkdir -p /data
ENV PORT=8003
ENV DB_PATH=/data/products.db
EXPOSE 8003
CMD ["node", "--experimental-sqlite", "index.js"]