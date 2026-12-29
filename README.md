# lg43un700

LG 43UN700 の RS-232C 端子を通じて、電源、入力、画質、音量など全38項目を英語名で操作する Go 製 CLI です。macOS と Raspberry Pi OS を対象としています。

## 最初の確認

ビルド済みの実行ファイルを使う場合、Go は不要です。以下はプロジェクト直下で macOS 用のファイルを使う例です。

```sh
./bin/lg43un700 --help
./bin/lg43un700 list
./bin/lg43un700 list input-main
./bin/lg43un700 --dry-run set brightness 50
./bin/lg43un700 ports
```

`--dry-run` はポートを開かず、送信する文字列を表示します。上の例では `"kh 01 32\r"` と表示されます。引用符は表示用で、末尾の `\r` は実際には1バイトの CR です。

## 接続と操作

1. RS-232C に対応するポートまたは USB–RS-232C 変換アダプターと、クロス結線のケーブルを用意します。配線とモニターの Set ID は [LG 取扱説明書の17〜18ページ](https://gscs-b2c.lge.com/open/downloadFile?fileId=N1jlZu3AyF2KRysS30LxA#page=17) を参照してください。
2. `ports` で接続先を確認します。表示されるのは OS 上の候補で、モニターの検出結果ではありません。macOS では `/dev/cu.usbserial-…`、Raspberry Pi OS では `/dev/ttyUSB0` などが候補です。
3. 下記の `PORT` を実際のパスに置き換え、まず `get power` で応答を確認します。オプションは `get`、`set` の前に置きます。

```sh
PORT=/dev/cu.usbserial-XXXX
./bin/lg43un700 --port "$PORT" get power
./bin/lg43un700 --port "$PORT" set input-main hdmi2
./bin/lg43un700 --port "$PORT" set brightness 50
./bin/lg43un700 --port "$PORT" --id 2 --timeout 3s get volume
./bin/lg43un700 --port "$PORT" set volume-mute on
```

- `list [項目名]` で英語名、通信コード、可能な操作、指定できる値を確認できます。明るさ、音量などの数値は10進数の 0〜100 です。
- `get` は現在値、`set` はモニターが応答で返した設定値を標準出力に1行で表示します。未定義の現在値は `0xNN` 形式で表示します。画面切換えの `swap` と初期化の `reset` は実行操作のため `set` 専用です。
- `--id` は10進数の 1〜10 で、既定値は 1 です。**`--id 0 set` は接続された全台を操作します。** この場合は送信完了まで待ち、`broadcast sent (unconfirmed)` と表示します。各台の反映は個別 ID で確認してください。`--id 0 get` は使用できません。
- モニターが機能に対応していない場合などに `NG` が返ります。拒否、応答の不一致、タイムアウト（既定2秒）は標準エラーに出力し、終了コード 1 を返します。応答がない場合はポート、アクセス権、結線、Set ID を確認してください。設定が既に反映された可能性があるので自動再送は行いません。

## ビルドとテスト

開発には Go 1.25.0 以上を使います。初回ビルド時に [go.bug.st/serial](https://pkg.go.dev/go.bug.st/serial) と依存モジュールを取得します。mise で Go を導入した後も古い goenv のパスを指す `GOROOT` が原因で起動できない場合は、同じシェルで `unset GOROOT` を実行してください。

```sh
go version
go mod download
go test ./...
go vet ./...
go build -trimpath -o bin/lg43un700 .
```

### Raspberry Pi 2 Model B

macOS 上で以下のコマンドを実行すると Raspberry Pi OS 用の実行ファイルができます。[基板のリビジョンごとの CPU 仕様](https://www.raspberrypi.com/products/raspberry-pi-2-model-b/) と、実行先の `dpkg --print-architecture` の結果を確認してください。

```sh
# 32 ビット版 Raspberry Pi OS (armhf)
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -o bin/lg43un700-linux-armv7 .

# 64 ビット版 Raspberry Pi OS (arm64)
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o bin/lg43un700-linux-arm64 .
```

対応するファイルを Raspberry Pi に `lg43un700` という名前でコピーし、次のように実行します。

```sh
chmod +x ./lg43un700
./lg43un700 ports
./lg43un700 --port /dev/ttyUSB0 get power
```

## 通信仕様と資料の差異

参照資料は `.notes/srial-commands-reference/` の2枚と [LG 43UN700 日本語取扱説明書の32〜34ページ](https://gscs-b2c.lge.com/open/downloadFile?fileId=N1jlZu3AyF2KRysS30LxA#page=32) です。通信条件は 9600 bps、8 データビット、パリティなし、1 ストップビット、ASCII です。Set ID とデータを2桁の16進数に変換し、取得には `FF` を送ります。例えば明るさ50の設定では `kh 01 32\r` を送り、`h 01 OK 32\r` を正常応答として扱います。応答は OK/NG とデータの間にもスペースが入り、末尾は CR です（実機 43UN700T-B で確認。資料の `OK32x` 形式とは異なります）。また実機では `FF` による状態取得は多くの項目で `NG ff` となり未対応です（入力切替 `xb` は `OK ff` を返します）。

33ページの範囲表と34ページの詳細表が異なる場合は詳細表を優先しています。機種や設定状態によってモニターが受け付けない値があります。

| 項目 | CLI の値と送信データ | 資料上の注意点 |
| --- | --- | --- |
| `aspect-main` | `cinema1` → `03`、`cinema2` → `04` | 範囲表の上限は `02` |
| `pbp-pip` | `pbp-4p` → `0C` | 範囲表の上限は `09` |
| `response-time` | `off` → `04` | 範囲表の上限は `03` |
| `displayport-version` | `1.2-00` → `00`、`1.2-01` → `01`、`1.4` → `02` | 詳細表では `00` と `01` が共に 1.2。実機のバージョンとの対応は未確認 |
