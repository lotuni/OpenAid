# フロントエンド デバッグ用コンテナ (node, npm, tsc, vite が使える)
FROM node:24-alpine

WORKDIR /app

# 依存関係を先にインストールしてレイヤーキャッシュを効かせる
COPY package.json package-lock.json ./
RUN npm ci

COPY . .

EXPOSE 5173

# --host でコンテナ外 (ホスト) からアクセス可能にする
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]
