FROM node:20-slim
WORKDIR /app
COPY package.json .
RUN npm install
COPY index.js .
RUN mkdir -p /app/data
EXPOSE 8003
CMD ["npm", "start"]