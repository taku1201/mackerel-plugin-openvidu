# 0001 グラフ定義とメトリクス値の出力を分ける

## 状態

承認済み

## 背景

総セッション数の `openvidu.sessions` と録画中のセッション数の `openvidu.recording.sessions` は、どちらもグラフ内の名前が `sessions` です。[go-mackerel-plugin v0.1.3](https://github.com/mackerelio/go-mackerel-plugin/blob/v0.1.3/mackerel-plugin.go#L272-L305) はグラフ内の名前で値を検索し、その後にグラフ名を付けます。このままでは両方に同じ値を出力します。

## 決定

グラフ定義を出力するときはグラフ名とメトリクス名を分けます。値を出力するときは同じ定義から両者を連結したキーを作り、`sessions` と `recording.sessions` を区別します。どちらもライブラリが接頭辞を付けます。

## 結果

既存の名前とグラフを維持し、録画数を別のグラフに表示できます。値の出力には `valuePlugin` を使う必要があります。ライブラリを更新するときは [出力テスト](../../pkg/output_test.go) でグラフ定義と出力のキーが一致し、総数と録画数が別々の値になることを確認します。実際の Mackerel でのグラフ表示は未確認です。
