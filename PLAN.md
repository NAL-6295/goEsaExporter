# goEsaExporter リファクタリング計画

## 現状分析

- **ファイル構成**: `main.go`(191行) + `post.go`(25行) の2ファイルのみ
- **go.mod が存在しない**: モジュール管理が未対応
- **テストが一切ない**
- **全ロジックが main パッケージに密結合**
- **エラー処理が panic() 多用**
- **グローバル変数への依存**

---

## フェーズ 1: 基盤整備

### 1-1. Go Modules の導入
- `go mod init` で `go.mod` を作成
- `go mod tidy` で依存関係を整理
- `go.sum` を生成

### 1-2. GitHub Actions の更新
- `.github/workflows/go.yml` を最新の Go バージョン・Actions に更新
- `actions/setup-go@v2` → `v5` へ更新
- `actions/checkout@v2` → `v4` へ更新
- `go get` ベースの依存取得を Go Modules ベースに変更

---

## フェーズ 2: 構造の分離（パッケージ分割）

現在 `main.go` に混在しているロジックを責務ごとに分離する。

### 目標ディレクトリ構成
```
goEsaExporter/
├── main.go                  # エントリポイント（CLI引数解析 + オーケストレーション）
├── post.go                  # データ構造定義（変更なし）
├── client/
│   └── client.go            # esa.io API クライアント
├── exporter/
│   └── exporter.go          # ローカル保存ロジック（ToLocal, DownloadImage）
└── config/
    └── config.go            # 設定構造体（グローバル変数の排除）
```

### 2-1. `config` パッケージの作成
- グローバル変数 (`esateam`, `ext`, `endpoint`, `basepath`) を `Config` 構造体にまとめる
- CLI フラグの解析結果を `Config` に格納
- バリデーション（token/team が空でないか等）を追加

```go
type Config struct {
    Token      string
    Team       string
    RootPath   string
    Mode       string // "md" or "json"
    Endpoint   string
    Extension  string // ".md" or ".json"
    EsaTeam    string // "teamname.esa.io"
    ExportPath string
}
```

### 2-2. `client` パッケージの作成
- `requestPage()` のHTTP通信部分を `client.Client` に抽出
- `context.Context` 対応を追加
- 適切なエラーハンドリング（panic → error 返却）

```go
type Client struct {
    httpClient *http.Client
    token      string
    endpoint   string
    team       string
}

func (c *Client) FetchPosts(ctx context.Context, page int) (*Posts, error)
```

### 2-3. `exporter` パッケージの作成
- `ToLocal()` と `DownloadImage()` を `Exporter` 構造体のメソッドに移動
- ファイルI/O とコンテンツ変換ロジックの分離

```go
type Exporter struct {
    config *config.Config
}

func (e *Exporter) SavePost(post Post, exportPath string) error
func (e *Exporter) DownloadImage(url, exportPath, replacePath string) (string, error)
```

### 2-4. `main.go` の簡素化
- CLI引数解析 → Config 生成 → Client/Exporter 生成 → ループ実行
- main は薄いオーケストレーション層のみに

---

## フェーズ 3: エラーハンドリングの改善

### 3-1. panic() の排除
以下の箇所を `error` 返却に変更:
- `main.go:44` — mode不正時 → `fmt.Fprintf(os.Stderr, ...)` + `os.Exit(1)`
- `main.go:52` — ディレクトリ作成失敗 → エラー返却
- `main.go:62` — ファイルオープン失敗 → エラー返却
- `main.go:85,95` — HTTP リクエスト失敗 → エラー返却
- `main.go:126` — ディレクトリ作成失敗 → エラー返却
- `main.go:156` — ファイルオープン失敗 → エラー返却

### 3-2. HTTP レスポンスの検証
- ステータスコードの確認を追加（現在は未検証）
- `json.Decode` のエラーハンドリングを追加（`main.go:99` で無視されている）

### 3-3. DownloadImage のエラー処理統一
- `main.go:182-185` のコメントアウトされた panic を削除
- error を返す形式に統一

---

## フェーズ 4: コード品質の改善

### 4-1. 定数化
- `endpoint` (`"https://api.esa.io/v1"`) → `const`
- `basepath` (`".esa.io"`) → `const`
- ファイルパーミッション `0644`, `0666` → 名前付き定数
- レートリミット待機時間 `12 * time.Second` → 設定可能パラメータ

### 4-2. 非効率なコードの修正
- `strings.Index(url, target) < 0` → `strings.Contains()` に変更（`main.go:144`）
- `strings.Replace(md, url, ..., 1)` → `strings.ReplaceAll()` が適切な箇所を確認
- パスの結合を全て `filepath.Join()` に統一（`main.go:153` の `postImagePath+ext`）

### 4-3. ディレクトリ作成の改善
- `os.Mkdir` → `os.MkdirAll` に変更（親ディレクトリが存在しない場合に対応）
- `Exists()` チェック + `Mkdir` の代わりに `MkdirAll` を直接使用（TOCTOU 回避）

### 4-4. context.Context の導入
- HTTP リクエストに `context.Context` を使用
- タイムアウト設定の追加

---

## フェーズ 5: テストの追加

### 5-1. ユニットテスト
- `config` パッケージ: バリデーションのテスト
- `client` パッケージ: `httptest.Server` を使ったモックテスト
- `exporter` パッケージ: `ToLocal` / `DownloadImage` のテスト

### 5-2. テスト可能性の確保
- HTTP クライアントをインターフェース化し、テスト時にモック差し替え可能に
- ファイルシステム操作は `os.TempDir()` を使ったテスト

---

## 実施順序のまとめ

| ステップ | 内容 | 影響範囲 |
|---------|------|---------|
| 1 | go.mod 導入 + CI 更新 | ビルド基盤 |
| 2 | config パッケージ作成（グローバル変数排除） | main.go |
| 3 | client パッケージ作成（API通信の分離） | main.go |
| 4 | exporter パッケージ作成（保存ロジックの分離） | main.go |
| 5 | main.go 簡素化 | main.go |
| 6 | エラーハンドリング改善（全パッケージ） | 全体 |
| 7 | コード品質改善（定数化、非効率修正） | 全体 |
| 8 | テスト追加 | 新規ファイル |
