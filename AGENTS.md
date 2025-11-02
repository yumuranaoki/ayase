# Ayase 開発ガイド

Ayase プロジェクトの開発に関する詳細なガイドです。

## 技術スタック

### Frontend
- **Electron 27.0+** - デスクトップアプリケーション
- **React 18.2+** - UI フレームワーク
- **TypeScript 5.2+** - 型安全
- **Zustand 4.4+** - 状態管理
- **Axios 1.6+** - HTTP クライアント

### Build Tools
- **Webpack 5** - バンドラー
- **ts-loader** - TypeScript ローダー
- **Electron Builder** - アプリケーション配布

### Dev Tools
- **ESLint 8** - コード解析
- **Prettier 3** - コードフォーマット
- **Jest 29** - テストフレームワーク

---

## 環境構築

### 1. 必要なツールのインストール

```bash
# Node.js 16+ と npm 7+ をインストール
node --version  # v16.0.0 以上
npm --version   # 7.0.0 以上
```

### 2. プロジェクトのセットアップ

```bash
# リポジトリをクローン
git clone https://github.com/yumuranaoki/ayase.git
cd ayase

# 依存関係をインストール
npm install
```

### 3. 開発サーバーの起動

```bash
# メインプロセスとレンダラープロセスを同時起動
npm run dev

# または別々のターミナルで実行
# ターミナル1: npm run watch-main
# ターミナル2: npm run watch-renderer
```

---

## プロジェクト構造

```
src/
├── main/                       # Electron メインプロセス
│   ├── index.ts               # アプリケーションエントリポイント
│   ├── menu.ts                # メニュー設定
│   ├── ipc/                   # IPC ハンドラー
│   │   ├── index.ts
│   │   ├── github.ts          # GitHub API ハンドラー
│   │   ├── settings.ts        # 設定ハンドラー
│   │   └── util.ts            # ユーティリティハンドラー
│   └── utils/
│       └── isDev.ts           # 開発環境判定
│
├── renderer/                   # React レンダラープロセス
│   ├── index.tsx              # React エントリポイント
│   ├── App.tsx                # ルートコンポーネント
│   ├── App.css
│   ├── pages/                 # ページコンポーネント
│   │   ├── PullRequests.tsx
│   │   ├── Notifications.tsx
│   │   ├── Settings.tsx
│   │   └── Pages.css
│   ├── components/            # UI コンポーネント
│   │   ├── Sidebar.tsx
│   │   ├── PRCard.tsx
│   │   ├── NotificationCard.tsx
│   │   ├── Sidebar.css
│   │   ├── PRCard.css
│   │   └── NotificationCard.css
│   ├── services/
│   │   └── api.ts             # API 通信層
│   ├── store/
│   │   └── appStore.ts        # Zustand ストア
│   ├── preload.ts             # プリロードスクリプト
│   └── styles/
│       └── index.css          # グローバルスタイル
│
└── shared/                     # 共有コード
    ├── types.ts               # 型定義
    └── constants.ts           # 定数
```

---

## コマンド一覧

```bash
# 開発環境起動
npm run dev

# アプリケーションのビルド
npm run build

# ビルド済みアプリを実行
npm run start

# リント実行
npm run lint

# フォーマット実行
npm run format

# 型チェック
npm run typecheck

# テスト実行
npm run test
```

---

## 開発フロー

### コード規約

- **TypeScript**: 厳密な型チェック（strict mode）を使用
- **命名規則**:
  - コンポーネント: PascalCase (e.g., `PullRequestsPage`)
  - ファイル: kebab-case (e.g., `pull-requests.tsx`)
  - 変数・関数: camelCase (e.g., `fetchPullRequests`)
  - 定数: UPPER_SNAKE_CASE (e.g., `GITHUB_API_BASE_URL`)
- **React**: Functional Components + Hooks を使用
- **スタイル**: CSS Modules または Plain CSS

### 新機能の追加

1. **型定義を追加** (`src/shared/types.ts`)
   ```typescript
   export interface MyNewType {
     id: string;
     // ... properties
   }
   ```

2. **定数を追加** (`src/shared/constants.ts`)
   ```typescript
   export const MY_NEW_CONSTANT = 'value';
   ```

3. **IPC ハンドラーを追加** (必要な場合)
   ```typescript
   // src/main/ipc/newHandler.ts
   export const setupNewHandlers = () => {
     ipcMain.handle('channel-name', async (event, ...args) => {
       // 処理
     });
   };
   ```

4. **API サービスを追加** (必要な場合)
   ```typescript
   // src/renderer/services/api.ts
   export const apiService = {
     newService: {
       method: async () => {
         // ...
       }
     }
   };
   ```

5. **コンポーネントを作成**
   ```typescript
   // src/renderer/components/MyComponent.tsx
   import React from 'react';
   import './MyComponent.css';

   interface MyComponentProps {
     // ... props
   }

   export const MyComponent: React.FC<MyComponentProps> = ({ ... }) => {
     return <div>...</div>;
   };
   ```

### コードスタイル

```bash
# リントを実行
npm run lint

# 自動フォーマット
npm run format

# 型チェック
npm run typecheck
```

---

## API 連携方法

### GitHub API の使用方法

GitHubのAPIと連携するためのパターン:

```typescript
// src/renderer/services/api.ts
import axios from 'axios';

const githubAPI = axios.create({
  baseURL: 'https://api.github.com',
  headers: {
    Authorization: `token ${process.env.GITHUB_TOKEN}`
  }
});

// PR一覧の取得
export const fetchPullRequests = async () => {
  const response = await githubAPI.get('/user/repos');
  return response.data;
};

// 通知の取得
export const fetchNotifications = async () => {
  const response = await githubAPI.get('/notifications');
  return response.data;
};
```

### Electronでのプロセス間通信（IPC）

メインプロセスとレンダラープロセス間の通信:

```typescript
// メインプロセス: src/main/index.ts
ipcMain.handle('get-pull-requests', async (event, org, repo) => {
  // GitHub APIからPRを取得
  return await fetchPullRequests(org, repo);
});

// レンダラープロセス: src/renderer/services/api.ts
export const getPullRequests = async (org: string, repo: string) => {
  return await window.electron.ipcRenderer.invoke('get-pull-requests', org, repo);
};
```

---

## よくある開発タスク

### GitHub API に新しいエンドポイントを追加する

1. `src/main/ipc/github.ts` にハンドラーを追加
2. `src/shared/constants.ts` に IPC チャネル名を追加
3. `src/renderer/services/api.ts` にメソッドを追加
4. `src/renderer/store/appStore.ts` にストアメソッドを追加

### 新しいページを追加する

1. `src/renderer/pages/NewPage.tsx` を作成
2. `src/renderer/App.tsx` にページタイプを追加
3. `src/renderer/components/Sidebar.tsx` にナビゲーション項目を追加
4. スタイルを `Pages.css` に追加

### 新しいコンポーネントを追加する

1. `src/renderer/components/NewComponent.tsx` を作成
2. `src/renderer/components/NewComponent.css` でスタイルを定義
3. 他のコンポーネントから import して使用

---

## デバッグ

### DevTools を開く

開発環境では自動的に DevTools が開きます。

```typescript
// src/main/index.ts
if (isDev()) {
  mainWindow.webContents.openDevTools();
}
```

### コンソールログを確認する

```bash
# DevTools の Console タブを確認
# または メインプロセスのコンソール出力を確認
```

### ホットリロードが機能しないときは

```bash
# Webpack Dev Server を再起動
npm run watch-renderer

# または完全に再起動
npm run dev
```

---

## テストとビルド

### テストの実行

```bash
npm run test
```

### 開発ビルド

```bash
npm run build
```

### macOS アプリケーションのパッケージ化

```bash
# DMG と ZIP ファイルを生成
npm run dist
```

出力先: `dist/` ディレクトリ

---

## トラブルシューティング

### 問題: `Module not found` エラー

**解決策**: `src/` ディレクトリの構造を確認し、path alias が正しく設定されているか確認

```typescript
// tsconfig.json で確認
"paths": {
  "@shared/*": ["src/shared/*"],
  "@renderer/*": ["src/renderer/*"],
  "@main/*": ["src/main/*"]
}
```

### 問題: GitHub API エラー

**解決策**:
- GitHub Token が正しく設定されているか確認
- Token のスコープが十分か確認 (`repo`, `notifications`)
- API レート制限に達していないか確認

### 問題: レンダラープロセスと通信できない

**解決策**:
- IPC チャネル名が一致しているか確認
- Preload スクリプトが正しく設定されているか確認
- DevTools で IPC メッセージを確認

---

## セキュリティ考慮事項

- GitHub Token はユーザーの認証情報として厳重に管理
- トークンは macOS の Keychain に安全に保存
- トークンは環境変数では保管せず、セキュアストレージを使用
- API レスポンスのキャッシング時はメモリのみ使用

---

## アーキテクチャ

```
┌─────────────────────────────┐
│   macOS Application Shell   │
│      (Electron Main)        │
└──────────────┬──────────────┘
               │
        ┌──────┴───────┐
        │              │
   ┌────▼──────┐   ┌───▼──────┐
   │ Renderer  │   │ IPC      │
   │ (React)   │   │ Handlers │
   └────┬──────┘   └───┬──────┘
        │              │
        └──────┬───────┘
               │
        ┌──────▼──────────┐
        │  GitHub API     │
        │ (REST/GraphQL)  │
        └─────────────────┘
```

---

## 参考リンク

- [Electron ドキュメント](https://www.electronjs.org/docs)
- [React ドキュメント](https://react.dev)
- [TypeScript ドキュメント](https://www.typescriptlang.org/docs/)
- [GitHub API リファレンス](https://docs.github.com/en/rest)
- [Zustand ドキュメント](https://github.com/pmndrs/zustand)

---

## 質問・問題報告

- [GitHub Issues](https://github.com/yumuranaoki/ayase/issues) で質問や問題を報告してください
- [Discussions](https://github.com/yumuranaoki/ayase/discussions) で一般的な質問をしてください

---

Happy coding! 🚀
