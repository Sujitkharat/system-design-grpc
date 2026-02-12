FROM node:18-alpine
WORKDIR /app

COPY services/api-gateway/package.json .
RUN npm install

COPY services/api-gateway .

# Now proto is available in build context
COPY proto ./proto

EXPOSE 3000
CMD ["node", "index.js"]
