# macresolver

macOS の `/etc/resolver` を日本語で安全に管理するコマンドです。

対応環境: macOS 13 以降、Apple silicon。

## インストール

### mise

```sh
mise use -g github:haruyuki-16278/macresolver
mise exec -- macresolver --version
```

### Homebrew

```sh
brew install haruyuki-16278/tap/macresolver
```

## 使用例

```sh
macresolver
macresolver list
macresolver add marusaba.net 172.16.13.141
macresolver remove marusaba.net
macresolver restore marusaba.net
macresolver check manage.marusaba.net
macresolver flush
```

設定の変更には管理者アカウントによる承認が必要です。オプションは位置引数の前後に指定できます。
