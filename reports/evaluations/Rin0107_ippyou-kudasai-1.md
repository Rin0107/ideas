# 評価 1: Rin0107/ippyou-kudasai (v0.2)

- 日付: 2026-11-29
- 結論: **iterate** — 主力のアプリなので drop にせず磨き続ける (体験の核が本番で動かない)
- 核が動く: false / わくわく 1 / 品質 1
- 一番の弱点: 二択を投げても答える・票・結果の API が無いので、誰からも一票が届かず、アイディアの『数分で 12 対 5 になる』瞬間が一度も起きない。

## まとめ
パスキー登録・同意・二択の投稿と、個人情報の検査 (端末とサーバー) は動くが、答える・投票・マイページ・『こっちにした』の API がすべて 404 で、体験の核が通らない。着せ替えの名残の写真保存の API が本番で生きているのも守りに反する。

## バグ
- [security] 着せ替えの名残の /api/clothes (写真を 300KB まで受け取って保存)・/api/outfits・/api/export が本番で生きている。『文字だけ・写真なし』の守りとプライバシーポリシーに反し、顔などが写り得る画像を知らせずに保存できる
- [security] CSP の connect-src に使っていない https://api.open-meteo.com が残り、DATA.md も服・天気・選んだ市の説明のままで実際の扱いと合っていない
- src/worker/api.ts の ROUTES に GET deck・POST questions/:id/vote・GET mine・GET voted・POST questions/:id/decide・DELETE questions/:id・POST questions/:id/report が無く、本番ですべて 404。答える・票の割合・『こっちにした』・通報・マイページの一覧が全部使えない
- エラーの文が『見つからない』だけで、何が起きたか分からない
- v0.2 の AC を確かめる e2e が無く (smoke 8 件だけ)、核が 404 なのを見逃している
- 聞くの入力欄に見える見出しも placeholder も無く、どれが問い・A・B か分からない
- はじめの画面に開発用の goal の文がそのまま出ていて、見出しもローマ字の ippyou-kudasai
- カード型 (案 C) の見た目と A 朱・B 青緑の色分けが、投げる・答える画面に無い
- Permissions-Policy の bluetooth が Chrome で Unrecognized feature の警告になる
- プライバシーポリシーの問い合わせ先が『準備中』のまま
