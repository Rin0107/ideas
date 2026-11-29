# 評価 2: Rin0107/yume-nikki (v0.3)

- 日付: 2026-11-29
- 結論: **iterate** — 主力のアプリなので drop にせず磨き続ける (体験の核が本番で動かない)
- 核が動く: false / わくわく 1 / 品質 1
- 一番の弱点: ログインしても夢を書く入力欄がどこにもなく、起き抜けの断片を 10 秒で残すという一番の体験がまったくできない。

## まとめ
パスキーの登録・ログイン・アカウント削除と、CSP・Cookie・外部通信ゼロの守りはできているが、夢の画面と API がなく雛形の服の写真・コーデ API が残ったままで、体験の核は 1 つも通らない。

## バグ
- [security] 雛形の服の写真 API (POST /api/clothes・GET /api/clothes/:id/photo) が本番で生きていて、JPEG・WebP の画像を D1 に保存できる (v0.3 の goal で片付けるはずのもの。夢日記には要らない)
- [security] 雛形のコーデ API (POST /api/outfits。気温・湿度・降水量の欄) と、天気の外部通信の許可 (wk.json の egress_allow: api.open-meteo.com) が残っている
- [security] 規約に同意していない (agreedVersion 0) 利用者でも、書く API (POST /api/clothes) が検査の段まで通る。サーバー側で同意を確かめていない
- 夢の API (GET・POST /api/dreams、/api/feed) が本番で 404。client.ts だけ先にあって、worker の ROUTES が雛形のまま
- ログイン後のホームに入力欄・日記・キーワード検索・公開の切り替え・新着の流れ・スタンプがない (体験の核 1〜3 がすべてない)
- 初回に規約の同意を求める画面がない
- ログイン後の画面から規約・プライバシーポリシーを開けない
- データの書き出し (/api/export) が夢ではなく clothes・outfits を返す
- ウェルカム画面に開発用の goal の文 (data-testid=goal) がそのまま出ている
- ログイン後の画面にスタイルが当たっておらず、白い画面のまま (夜の色・夜明けの色のデザインがない)。ボタンがくっついて並ぶ
- e2e が守りの smoke テストだけで、夢の投稿・閲覧・公開・スタンプのテストがない
- 見出しやアプリ名 (manifest の name も) が英字の yume-nikki のまま
