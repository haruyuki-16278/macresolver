# TODO

この作業ツリーは公開前の実装途中です。公開や実機での DNS 設定変更はまだ行っていません。

## P0: 特権操作の安全性とテスト

- [ ] `apply.Write` / `Remove` / `Flush` の前に `/private/etc` と `/private/etc/resolver` を検証する。シンボリックリンク、root 以外の所有者、グループ・その他の書き込み権限、ACL があれば中止する。
- [ ] 実行ユーザーの `admin` グループ所属を確認し、管理者でなければ `sudo` を呼ばずに中止する。
- [ ] 確認時の状態を確定直前に再確認し、変更されていたら中止する。root 所有の一時ファイルを検証し、確定後の内容も確認する。
- [ ] 失敗時に `/private/etc/.macresolver-*.tmp` を片付ける。`mv -n` で対象が作成済みだったケースを検出する。
- [ ] `internal/apply` に偽 Runner を使うテストを追加し、sudo の絶対パス・引数配列・環境変数・失敗段階を検証する。
- [ ] `privileged.CheckDirectory` の安全確認を、実際の特権操作経路から必ず呼び出す。
- [ ] `add`、`remove`、`restore`、`flush` を使い捨て macOS 環境で実機統合テストする。テスト後に resolver 設定を削除し、キャッシュ消去も確認する。

## P1: 仕様との機能差分

- [ ] `check` を完成させる。`scutil --dns` とディスク上の設定の照合、最長ドメイン一致、競合検出、A/AAAA 問い合わせ、UDP 切り詰め時の TCP 再試行、全体3秒制限を実装・テストする。
- [ ] resolver ファイルの読み取りを完成させる。DNS サーバーごとのポート、`nameserver` のアドレス末尾ポート形式、未知項目の注記を扱い、symlink・特殊ファイル・読み取り失敗を安全に表示する。
- [ ] 対話メニューの削除・確認・復元・キャッシュ消去を実装する。不正入力の再質問、Control-D/Control-C、操作後にメニューへ戻る動作もテストする。
- [ ] 終了コードと日本語エラーを仕様に照らして確認する。特に確定前・確定後・確定途中の失敗を区別する。

## P2: 配布と公開準備

- [ ] README のインストール手順を検証する。Homebrew tap/formula は別リポジトリで作成・確認し、mise と Homebrew の Apple silicon 環境でインストール試験を行う。
- [ ] CI と GoReleaser の設定を実行検証する。タグから draft release、checksums、provenance attestation を生成し、公開前に検証できることを確認する。
- [ ] 公開前に macOS 13 以降のサポート範囲、mise の最低要件、署名/quarantine の挙動を確認する。
- [ ] `--help` の全例、README の例、CLI の全サブコマンドを自動テストする。

## 確認済みの範囲

- Go 1.27.5 / macOS arm64 で `mise exec -- go test -count=1 ./...`、`mise exec -- go vet ./...` が成功。
- darwin/arm64 のビルド、`--help`、`--version`、読み取り専用の `list`、pipe と疑似端末の起動分岐を確認。
- sudo を伴う `/etc/resolver` の変更、実DNS問い合わせ、CI/release、Homebrew/mise の配布インストールは未確認。

## 再開時の基本確認

```sh
mise exec -- go test -count=1 ./...
mise exec -- go vet ./...
GOOS=darwin GOARCH=arm64 mise exec -- go build ./cmd/macresolver
```
