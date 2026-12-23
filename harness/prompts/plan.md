# plan — 今夜の task を作る (v4)

評価のあと (または最初の版) に、次の版の **task を 20 件以上** 作る。夜の tick (Sonnet) は 30 分に 1 回、14 回動く。
1 件は **1 tick (30 分) で作り切れる** 大きさ。Sonnet は考えずに、書いてあるとおりにやる。

## 1. 読む
- 最新の評価 (`reports/evaluations/<repo>-<n>.md`): 「一番の弱点」と「バグ」
- idea.md の全文と `## 履歴`
- **画面の見本**: `ideas_wakuwaku/<ID>/ui-mock.html` と、idea.md の `## デザイン` の「決定」(持ち主が選んだ案)。**画面はこの見本のとおりに作る**。見本を開いて (Read)、選んだ案の章の色・字・余白・部品・配置・文言を読む。アプリの `docs/design-system.md` と `src/style.css` も読む
- 昨夜の task の結果: `gh issue list --repo <repo> --milestone <今のマイルストーン> --state all --json number,title,state,labels`。
  `wk:blocked` のものはコメント (`試行 … が失敗`) を `wk comments <N> --repo <repo>` で読み、**なぜ Sonnet が詰まったか** を知る (大きすぎた・やることが曖昧・テストが厳しすぎた)
  - 原因が **受け入れテストの側** (待ちが足りない・環境で揺れる・前のテストと矛盾) で、作りは issue どおりなら、作り直さずにテストだけ直す:
    テストのブランチ (`origin/wk/t<N>`) の worktree でテストを直し、`wk retest <N> --dir <worktree> --reason "<なぜ>"`。
    wk が「直したテストも今の main では落ちる」を確かめ、ブランチに足して sha を書き直し、blocked と試行の数を外す。tick の中では使えない (11-24 の #107 は AC-3 が setTimeout(0) 1 回の待ちで、CI だけ落ちた)
- **人の issue**: `wk inbox`。持ち主が朝に書いた「思ったこと・やってほしいこと」。**全部** を task にするか、しない理由を書く (wk plan が漏れを止める)
  - task にしたものは `from` に `owner/repo#n` を書く。wk plan がその issue に task の番号を書いて閉じる
  - しないもの (安全・お金の決まりに反する・意味が取れない) は `declined` に理由を書く。wk plan が理由を書いて閉じる

## 2. 版の goal を決める
「一番の弱点」と人の issue から、今夜で成立させる体験を 1〜2 文に。`[security]` のバグがあれば最初の task にする。
- **計画の前に、アプリで `npm audit --audit-level=high` を流す**。落ちれば (新しい advisory)、tick の CI の security が赤になり、どの task も `wk land` できない。「`npm audit fix` で package-lock.json だけを直す」task を **最初** に置く (paths は `package-lock.json` だけ、受け入れテストは lock の該当パッケージの版を見る)。2026-12-01 に cross-spawn 7.0.6 の critical で yofukashi-seiza の task が全部止まった
- **見本があるのに、アプリの `docs/design-system.md` が雛形のまま (`<!--` が残る) なら、画面の task より先に「見本の案を design-system.md と src/style.css に写す」task を置く** (role `designer`)。
  見本の選んだ案の色・字の段・余白・角・影・動き・部品を、`:root` の CSS 変数と部品の class にする。受け入れテストは、style.css に見本の主な色の変数があること・design-system.md に `<!--` が残っていないこと、など測れる形で。
  同じ task で **アプリ専用のアイコン** も作る (雛形の星のままにしない。2026-12-01 持ち主「着せ替えとかとべつの favicon、ホームスクリーンに登録したときも別のアイコンに」): 見本の色で、アプリの中身が一目で分かる絵を SVG で描き (`docs/icon.svg`)、`public/icons/icon-512.png`・`icon-192.png`・`icon-180.png` に書き出す。絵は真ん中 80% に収める (maskable で切られない)。32px でも見分けられる太さにする。受け入れテストは、3 つの PNG が雛形のものと違うこと (sha256 が雛形と一致しない)
  (2026-11-29 持ち主「デザイナー視点で見たらこれがどれだけやばいくそUIかわかると思うけど」: 4 つとも見本を選んでいたのに、計画が見本を読まず、灰色の既定のボタン・repo 名の見出し・goal の文がそのまま画面に出ていた)
- 見本と今の画面が大きく違うなら、それ自体を「一番の弱点」として扱う
- **ログインは Google だけ** (2026-12-09 持ち主「きせかえもほかも、ぱすきーじゃなくてGoogleろぐいんだけ、にして」)。パスキー・パスワード・メールのリンク・ほかの OAuth などのログインは作らない・計画しない。ログインの要るアプリ (持ち主が決めた例外) でも、ログインの task は Google だけで書く。形は yume-nikki などの `src/worker/google.ts` と同じ: OpenID Connect の id_token を Google の公開鍵で確かめる・scope は `openid` だけ (メール・名前・顔の画像を頼まない)・サーバーには sub の SHA-256 の指紋だけ・client secret は持たない。クライアント ID (公開してよい値) は `src/worker/google-client.ts`。ログインのないアプリにログインを足さない
- **見本にない画面も同じデザインシステムで** (2026-11-29 持ち主「見本にない最初のログイン画面とかも同じデザインシステムを作って一貫性のあるデザインにするようにして」): 最初のログイン・同意・規約とポリシー・問い合わせ・設定・失敗・空・読み込み中など、見本にない画面も、見本の案の色・字・余白・部品・語り口で作る。新しい部品が要るなら、先に `docs/design-system.md` の「部品」に足してから使う (同じ役目の部品を 2 つ作らない)。design-system.md に写す task では、見本にない画面で使う部品 (ボタンの段・入力・リンク・シート・知らせ・空と失敗の表示) も見本の調子で決めておく

## 3. 受け入れテストを先に書く
アプリの worktree を作り、**task ごとに、今は通らない受け入れテスト** を書く。完了条件はこのテストとコマンドで決まる。
```bash
APP=~/src/wakuwaku/<名前>
git -C $APP fetch origin
git -C $APP worktree add ~/src/wakuwaku/.wt/<名前>-plan --detach origin/main
cd ~/src/wakuwaku/.wt/<名前>-plan && npm ci
```
- テストはアプリの決まり (vitest・Playwright など) で書く。**task ごとに別のファイル** (例 `tests/plan/v0.10-03-weather-fast.test.ts`)
- 完了条件は **定量的で、コマンドの終了コードで判定できる** もの。例:
  - `npx vitest run tests/plan/v0.10-03-weather-fast.test.ts` (天気の取得が 2 秒以内、を測るテスト)
  - `npm run verify` (今までのテストと lint・型が通る。どの task にも入れる)
  - `test $(wc -c < dist/assets/index.js) -lt 300000`
  - 「見た目がよい」のような、測れない条件は書かない。測れる形 (要素がある・色のコントラスト比 ≥ 4.5・360px で横にはみ出さない) に直す
- 書いたら、そのテストが **今は落ちる** ことを自分で走らせて確かめる (wk plan も確かめ、通るものがあれば登録しない)
- テストは `.github/` `wk.json` `.claude/` などの守りの部分に置かない
- **前の受け入れテストと矛盾しないか** 確かめる。`tests/plan/`・`e2e/` だけでなく **`src/**/*.test.*` も含めたテストのファイル全部** を、変える画面・関数・class の名前と、変える値 (色・文言・CSS の値・時間) で grep する。両立しないなら、どちらを優先するか決め、古いテストのファイルを `paths` に入れて、steps に直し方 (どの AC をどう変えるか) を書く。11-21 の #22 は、古い e2e (AC-44-1) が変えてよいファイルの外にあり、2 回とも通せなかった。11-24〜11-29 も同じ形で 14 回 retry した (kisekae-closet #133 は `src/` の cutout.test.ts の `top: 0;`、ippyou-kudasai #34 は前の版の AC の色 `#e4572e`、yofukashi-seiza #14 は古い画面を見る e2e)
- **古いテストが「今のふるまい」を期待していないか** も見る。task が変えるふるまい (ステータス `401`・「押しても何もしない」・出ない要素) を、古いテストが期待として書いていれば矛盾。そのファイルを `paths` に入れ、steps にどの期待をどう変えるか書く (12-01 の yofukashi-seiza #82 は `stars.test.ts` の 401、yume-nikki #161 は `app.test.tsx` の「ミュートしたら何もしない」で 2 回ずつ retry)
- **受け入れテストの選択子が、今の画面のほかの要素に当たらないか** 確かめる。`getByRole`・`getByLabelText`・`getByText` の名前を `src/` で grep し、同じ名前・同じ role の要素 (入力欄・ボタン) がほかにあれば、`within(...)` や `data-testid` で範囲を絞る (12-01 の yofukashi-seiza #104 は `bubble()` が WordForm の入力欄にも当たり、作りでは通せなかった)
- **テストの結果を、流す時刻で変えない**: 時計・日時の字の幅・昼夜・日付で変わる画面を見るテストは、時刻を固定する (vitest は `vi.setSystemTime`、Playwright は `page.clock.setFixedTime` と `timezoneId`)。手元で通っても、CI は別の時刻・UTC で走る。すでにある e2e が main でも時刻によって赤くなるなら、それを直す task (画面の揃えを直すか、テストの時刻を固定する) を **最初** に置く。12-11 の yofukashi-seiza #231 は、作りは ok なのに、古い e2e (header-wide AC-2) が UTC 9・17・20 時台は main でも落ち、4 回 retry して blocked になった
- **受け入れテストは「今の main + その task の作り」だけで通る** ようにする。ほかの task が作る API・画面・関数を使うテストを書かない。使うなら、作る側の task を **前に** 置いて `after` に入れ、`steps` にも「#<前の task> が main に入っている前提」と書く。11-28〜12-01 に 6 回、後ろの task (一言の API・GET /api/gallery・書く画面) を待つテストで retry した
- **工場が変えられないファイルを、消す・変える task にしない**: アプリの `wk.json` の `protected` (例 `src/worker/auth.ts` `session.ts` `db.ts` `migrations/`)、仕様のフォルダ (`.tla` `.smt2` などの形式仕様)、`.github/` `.claude/`。guard と `wk land` が止めるので、steps・paths・受け入れテストに入れない (`grep` で確かめる)。どうしても要るなら task にせず `wk human` で頼み、その間はそのファイルを残したまま通る task にする。11-28〜11-30 に recommend.smt2・Access.tla・auth.ts の削除で 9 回 retry・human になった

## 4. task に分ける
1 件ごとに:
- `title`: 何をするか (短く)
- `purpose`: 目的 1〜2 文 (どの弱点・どの人の issue のためか)
- `steps`: やること。**ファイル名・関数名・値まで具体的に**。Sonnet が設計を考えなくてよいように。1 件 3〜8 手
- `checks`: 完了条件。`name` と `run` (アプリの root で実行するコマンド)。そのテストのコマンドと `npm run verify` を必ず入れる
- `tests`: その task の受け入れテストのファイル (worktree の root からの相対)
- `paths`: Sonnet が変えてよいファイル (`src/**`、`index.html` など)。広げすぎない
- `after`: 先に終わっていてほしい task の **添字** (0 から。前の task だけ)
- `from`: 元の人の issue (あれば)
- `role`: 画面なら `designer`、安全・壊れ方なら `sre` (省けば engineer)
- **画面の task (designer)**: steps に「見本 (ui-mock.html の <案の章の名前>) のとおり」と、写すもの (配置・色の変数・字の段・文言) を具体的に書く。受け入れテストに見た目の測れる条件を入れる (見本と同じ要素の並び・design-system.md の変数を使う・360px で横にはみ出さない・見出しはアプリの名前)。repo 名・goal の文・仕様の言葉を画面に出さない

大きすぎる (1 tick で終わらない・steps が 8 手を超える) ものは分ける。昨夜 blocked になったものは、理由を見て小さく分け直す。
20 件に届かなければ、弱点に効く磨き (速さ・分かりやすさ・スマホ幅・失敗の表示) で埋める。水増しの task (中身のないテストだけ) は作らない。

## 5. 登録する
```json
{"goal": "朝、天気を待たずに 3 秒で今日の服が決まる",
 "setup": "npm ci",
 "tasks": [{"title": "…", "purpose": "…", "steps": ["…"], "checks": [{"name": "天気が 2 秒以内", "run": "npx vitest run tests/plan/v0.10-01-weather.test.ts"}, {"name": "全体", "run": "npm run verify"}],
            "tests": ["tests/plan/v0.10-01-weather.test.ts"], "paths": ["src/**"], "after": [], "from": ["Rin0107/ideas#40"]}],
 "declined": [{"ref": "Rin0107/kisekae-closet#50", "reason": "位置情報を保存することになる (DESIGN §7)"}]}
```
```bash
wk plan --plan /tmp/wk-plan-<名前>-<日時>.json --dir ~/src/wakuwaku/.wt/<名前>-plan
```
- wk は形を検査し、テストが今は落ちることを確かめてから、issue (マイルストーン v0.<n>) とテストのブランチ (`wk/t<issue>`) を作る。
  前の計画の残りの issue と、人の issue は wk が閉じる
- 落ちたら、出たエラーのとおりに直して、もう一度 `wk plan`
- 終わったら worktree を片付ける: `git -C $APP worktree remove --force ~/src/wakuwaku/.wt/<名前>-plan`

PLAN.md の手順 3 で記録する (note は「計画 v0.<n>: <goal> (task <件数>)」)。
