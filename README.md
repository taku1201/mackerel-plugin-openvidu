# mackerel-plugin-openvidu

OpenVidu のセッション数、録画数、メディアノードの接続状況と CPU 負荷を Mackerel に送るためのメトリックプラグインです。会議のない時間帯でも、メディアノードの切断と API の取得失敗を区別できます。

[OpenVidu v2 REST API](https://docs.openvidu.io/en/stable/reference-docs/REST-API/) の `GET /openvidu/api/sessions` と `GET /openvidu/api/media-nodes` を使用します。メディアノードの一覧を取得するには Pro または Enterprise が必要です。

## インストール

Go と Git を使ってソースからビルドします。以下は Linux での配置例です。

```sh
git clone https://github.com/taku1201/mackerel-plugin-openvidu.git
cd mackerel-plugin-openvidu
go build -mod=readonly -o build/mackerel-plugin-openvidu ./cmd/mackerel-plugin-openvidu
sudo install -m 0755 build/mackerel-plugin-openvidu /usr/local/bin/mackerel-plugin-openvidu
```

## 認証と動作確認

OpenVidu のシークレットを `/etc/mackerel-agent/openvidu.secret` に 1 行で保存してください。引用符や `OPENVIDU_SECRET=` は付けません。ファイルの所有者をエージェントの実行ユーザーにし、そのユーザーだけが読めるようにします（例：モード `0600`）。

末尾の改行（LF または CRLF）は 1 つだけ取り除き、値の前後の空白は保持します。空のファイル、空白だけの値、複数行の値は使えません。

次の URL を実際の接続先に置き換え、エージェントの実行ユーザーで確認してください。

```sh
/usr/local/bin/mackerel-plugin-openvidu \
  -endpoint-url https://openvidu.example.com/openvidu/api \
  -secret-file /etc/mackerel-agent/openvidu.secret
```

`openvidu.collection.sessions_ok` と `openvidu.collection.nodes_ok` が両方とも `1` なら、両方の一覧を取得できています。

## mackerel-agent の設定

[mackerel-agent.conf](https://mackerel.io/ja/docs/entry/spec/agent) に次の設定を追加します。URL とファイルのパスを動作確認に使った値に合わせ、エージェントを再起動してください。

```toml
[plugin.metrics.openvidu]
command = "/usr/local/bin/mackerel-plugin-openvidu -endpoint-url https://openvidu.example.com/openvidu/api -secret-file /etc/mackerel-agent/openvidu.secret"
```

| 引数 | 指定する値 |
| --- | --- |
| `-endpoint-url` | 必須。末尾が `/openvidu/api` または `/openvidu/api/` の URL。認証には HTTPS を推奨 |
| `-secret-file` | シークレットを保存したファイルのパス |
| `-secret` | 既存設定との互換性のために使えるシークレットの直接指定 |
| `-metric-key-prefix` | メトリック名の接頭辞。既定値は `openvidu` |

認証には `-secret-file` と `-secret` のどちらか一方だけを指定します。既存の設定から移行するときは、ファイルでの動作を確認してから `-secret` とその値を `-secret-file` とパスに置き換えてください。設定ファイルとコマンドラインに秘密値を書かずに済みます。

## メトリック

表はプラグインが標準出力に書き出す既定の名前です。[Mackerel のカスタムメトリック](https://mackerel.io/ja/docs/entry/advanced/custom-metrics) には先頭に `custom.` が付きます。

| メトリック名 | 値 |
| --- | --- |
| `openvidu.sessions` | セッションの総数 |
| `openvidu.connections` | 全セッションの接続数の合計。参加人数とは限りません |
| `openvidu.media-nodes` | 切断中も含む登録ノード数 |
| `openvidu.nodes.connected` | 接続中のノード数 |
| `openvidu.nodes.disconnected` | 切断中のノード数 |
| `openvidu.collection.sessions_ok` | セッション一覧の取得成功は 1、失敗は 0 |
| `openvidu.collection.nodes_ok` | メディアノード一覧の取得成功は 1、失敗は 0 |
| `openvidu.cpu.max` | 接続中ノードの CPU 負荷の最大値（%） |
| `openvidu.recording.sessions` | 録画中のセッション数。セッションがなければ 0 |

接続中のノードがない場合や、接続中のノードの負荷に欠落や異常値（数値以外、0〜100 の範囲外）がある場合は CPU 負荷を出力しません。録画フラグに欠落や型の誤りがある場合は録画数を省きます。

## 監視時の注意点

最初に取得成否を確認します。`nodes_ok` が 1 で接続中の台数が 0 の場合、登録台数が 0 なら未登録、1 以上なら全台切断です。セッション数が 0 でもノードの接続状態は判定できます。

各 API のタイムアウトは本文の読み取りを含めて 5 秒です。リダイレクトは追跡しません。HTTP 200 以外の応答、通信エラー、不正な JSON、必須項目の欠落、一覧の件数不一致は取得失敗として扱います。

取得できなかった側の集計値は出力しません。両方の取得に失敗した場合も取得成否の 2 系列を 0 で出力して正常終了します。終了コードだけで判断せず、取得成否とメトリックの欠測を監視してください。認証引数の併用やファイルの読み取り失敗などの設定エラーでは異常終了します。
