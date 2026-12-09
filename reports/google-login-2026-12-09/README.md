# ログインを Google だけにする (2026-12-09)

持ち主の決定: 「きせかえもほかも、ぱすきーじゃなくてGoogleろぐいんだけ、にして」

## したこと

工場の tick ではなく、直接直した。理由:
- 認証はセキュリティの要で、tick の小さな task に分けると途中の版 (パスキーも Google もない・両方ある) が main に出る
- 守りの部分 (`src/worker/auth.ts` `db.ts` `migrations/`) にまたがり、tick は変えられない
- kisekae-closet は止めてあり、tick が回らない

各アプリの repo の `google-login` ブランチ (push 済み、**まだ merge していない**):

| アプリ | 中身 | verify |
|---|---|---|
| kisekae-closet | パスキーをやめ「Google ではじめる」だけに。e2e はテスト用の鍵で Google を偽る (`tests/e2e/google-login.ts`) | 466 件 ok |
| yume-nikki | 同上 (規約の版を 2 に) | 421 件 ok |
| kanarazu-hitori | 同上 (規約の版を 2 に) | 272 件 ok |
| ippyou-kudasai | 同上 (規約の版を 2 に) | 338 件 ok |
| yofukashi-seiza | ログインはもう使っていなかった。残っていた表 (users・passkeys・challenges・logins) を migration で消した | 337 件 ok |

形 (全アプリ共通、`src/worker/google.ts`):
- OpenID Connect の id_token を Google の公開鍵 (JWKS) で確かめる。**client secret は持たない**
- scope は `openid` だけ。メール・名前・顔の画像は頼まない・受け取らない
- サーバーには Google の sub の **SHA-256 の指紋** (`google_logins` の表) だけ
- state と nonce は D1 に 5 分、1 回だけ
- 引き継ぎ: パスキーのころのセッション (30 日) が残っている人は、設定の「Google をつなぐ」で同じアカウントに Google をつなげる。パスキーの中身は migration で消した

工場の決まり (このコミット): `harness/prompts/` (plan・task・build・evaluate・select・intake) に「ログインは Google だけ。パスキーや他のログインは作らない」を入れた。
`harness/PLAN.md` `TICK.md` `rubric.md`・`docs/DESIGN.md` §7.1・`docs/DESIGN-v3.md` §10 は、`wk sync` の守りのレビュー (guardian) が通さなかった (下の 3.)。

## 持ち主がすること

### 1. Google のクライアント ID を作る (秘密ではない。お金はかからない)
Google Cloud Console → API とサービス → 認証情報 → 「OAuth クライアント ID を作成」→ 種類「ウェブ アプリケーション」。アプリごとに 1 つ (1 つを共有してもよい):
- 承認済みの JavaScript 生成元: `https://<アプリ>.wakuwaku-factory.workers.dev` と `http://localhost:8787`
- 承認済みのリダイレクト URI: `https://<アプリ>.wakuwaku-factory.workers.dev/` と `http://localhost:8787/` (最後の `/` まで)
- OAuth 同意画面: 外部・scope は openid だけ・「本番」に公開 (テストのままだと登録した人しか入れない)

出たクライアント ID (`….apps.googleusercontent.com`) を、各アプリの **`src/worker/google-client.ts`** の `GOOGLE_CLIENT_ID = ""` に書いてコミットする。client secret は要らない・どこにも書かない。空のあいだは「Google のログインの準備ができていない」(503) になる。

### 2. google-login ブランチを main に入れる
クライアント ID を書いてから PR にして merge する (先に merge すると、その間だれもログインできない)。tick が main を進めるので、間があくほど衝突が増える。

### 3. 守りの部分 (エージェントは変えられない)
- `factory-protected.patch`: 計画・tick・採点基準・設計書に同じ決まりを入れる差分 (工場の repo の根で `git apply`)。守りのレビューの通さなかった理由 (2026-12-09):
  - 持ち主の決定かどうかが差分から確かめられない
  - 例外が kisekae-closet だけから yume-nikki・ippyou-kudasai・kanarazu-hitori に広がるように読める (実際はこの 3 つは前からパスキーでログインしていた)
  - sub の SHA-256 は仮名で、同じ人を追える。パスキーのランダム ID より弱い (持ち主に知っておいてほしい点)
  - Google への通信 (accounts.google.com への移動はブラウザ、公開鍵の取得は Worker から `www.googleapis.com`) を設計に書いていない。dist に Google の宛先は入れていないので、egress-guard と CSP は変えていない
- `<アプリ>-drop-passkey.patch` (4 つ): 2. の後に、各アプリで `git apply`。`src/worker/auth.ts` と `auth.test.ts`・db.ts のパスキーの関数・`@simplewebauthn/server` を消し、`passkeys` の表を DROP する migration を足し、`wk.json` の protected を `auth.ts` から `google.ts` に。google-login の上で verify が通るのを確かめてある
- `templates-web-db.patch`: 雛形 `templates/web-db/` を Google だけに (`cd templates/web-db && git apply ../../reports/google-login-2026-12-09/templates-web-db.patch`)。単体テスト 142 件 ok
- `harness/reviewers/sre.md` の 10 行目の後に 1 行足す:
  ```
  - ログインは Google だけか (2026-12-09 持ち主の決定)。パスキー・パスワード・メールのリンク・ほかの OAuth を足していないか。Google でも scope が openid だけ・sub は指紋だけ・client secret を持たないか
  ```

## 残っていること
- 手元の e2e (Playwright) は流していない (ほかの作業の wrangler dev が 8787 を使っていた)。PR の CI で流れる
- 採点のサブエージェントは本物の Google に入れない。evaluate.md に、e2e と同じテスト用の鍵で入る手順を書いた
