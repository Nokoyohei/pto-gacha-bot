# PandaTO Gacha Bot

PTO のデイリーガチャを自動化するツール

## 機能

- 複数アカウントのデイリーガチャ自動実行
- 結果をSQLiteデータベースに保存
- Webブラウザで結果を確認可能

## 技術スタック

- Go 1.21+
- chromedp (ブラウザ自動化)
- modernc.org/sqlite (Pure Go SQLite)
- React + Tailwind CSS (フロントエンド)

## セットアップ

```bash
# 依存関係インストール
go mod download
cd web && npm install && cd ..

# ビルド
cd web && npm run build && cd ..
go build -o pandaTO-gacha-bot.exe .
```

## 使い方

### credentials ファイル

```
[ユーザー名1]パスワード1
[ユーザー名2]パスワード2
```

### コマンド

```bash
# ガチャ実行
./pandaTO-gacha-bot.exe

# ヘッドレスモード（ブラウザ非表示）
./pandaTO-gacha-bot.exe --headless

# 結果表示サーバー起動
./pandaTO-gacha-bot.exe --server

# ポート指定
./pandaTO-gacha-bot.exe --server --port 3000
```

### オプション

| オプション | デフォルト | 説明 |
|-----------|-----------|------|
| `-credentials` | `credentials` | 認証情報ファイルのパス |
| `-db` | `draw_results.db` | データベースファイルのパス |
| `-headless` | `false` | ブラウザを非表示で実行 |
| `-server` | `false` | Webサーバーモードで起動 |
| `-port` | `8080` | Webサーバーのポート |

## 配布用ビルド

```bash
./dist.sh
```

`dist/` ディレクトリに配布用ファイルが生成されます。

## ディレクトリ構成

```
pandaTO-gacha-bot/
├── main.go                 # エントリーポイント
├── credentials             # 認証情報
├── draw_results.db         # SQLiteデータベース
├── internal/
│   ├── config/             # 設定読み込み
│   ├── browser/            # chromedp処理
│   ├── db/                 # データベース操作
│   └── server/             # Webサーバー
└── web/                    # Reactフロントエンド
```

## 注意事項

- Chrome/Chromiumがインストールされている必要があります
- ガチャは24時間に1回のみ実行可能です
