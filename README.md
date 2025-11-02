# Ayase

GitHub のプルリクエストと通知を効率的に管理するためのMac用ネイティブクライアントアプリケーション。

## 概要

Ayase は、GitHub上のプルリクエスト（PR）を一覧表示し、リアルタイムで通知を受け取ることができるMac用専用クライアントです。

## プロジェクト構成

```
ayase/
├── src/
│   ├── main/
│   │   ├── index.ts
│   │   ├── menu.ts
│   │   └── ipc/
│   │       ├── github.ts
│   │       ├── settings.ts
│   │       └── util.ts
│   ├── renderer/
│   │   ├── App.tsx
│   │   ├── pages/
│   │   │   ├── PullRequests.tsx
│   │   │   ├── Notifications.tsx
│   │   │   └── Settings.tsx
│   │   ├── components/
│   │   │   ├── PRCard.tsx
│   │   │   ├── NotificationCard.tsx
│   │   │   └── Sidebar.tsx
│   │   ├── services/
│   │   │   └── api.ts
│   │   └── store/
│   │       └── appStore.ts
│   └── shared/
│       ├── types.ts
│       └── constants.ts
├── public/
│   └── index.html
├── package.json
├── tsconfig.json
├── webpack.main.config.js
├── webpack.renderer.config.js
└── README.md
```

## 詳細なドキュメント

- **[AGENTS.md](./AGENTS.md)** - 詳細な開発ガイド（環境構築、プロジェクト構造、API連携など）
- **[CONTRIBUTING.md](./CONTRIBUTING.md)** - コントリビューションガイドライン

## Contribution

バグ報告や機能リクエストは、[Issues](https://github.com/yumuranaoki/ayase/issues)でお願いします。

プルリクエストも大歓迎です！コントリビューション前に、[CONTRIBUTING.md](./CONTRIBUTING.md)をご覧ください。

## License

MIT
