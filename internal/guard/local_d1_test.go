package guard

import "testing"

const localD1Cmd = "npx wrangler d1 migrations apply DB --local"

// 手元だけの migration の許しを、本番への操作に広げられないこと
func TestLocalD1Denies(t *testing.T) {
	for _, cmd := range []string{
		// 後ろに別の命令・引数を足す
		localD1Cmd + "; npx wrangler d1 execute DB --remote --command x",
		localD1Cmd + "\nnpx wrangler deploy",
		localD1Cmd + " || npx wrangler deploy",
		localD1Cmd + " | npx wrangler deploy",
		localD1Cmd + " & npx wrangler deploy",
		localD1Cmd + " && npx wrangler dev --remote",
		localD1Cmd + " \\\n --remote",
		localD1Cmd + "\\\n --remote",
		localD1Cmd + ` --re""mote`,
		localD1Cmd + " $X",
		localD1Cmd + " $(echo --remote)",
		localD1Cmd + "=false",
		localD1Cmd + " --no-local",
		localD1Cmd + " --env production",
		localD1Cmd + " --config x.jsonc",
		// 見えない所から引数を足す
		"echo --remote | xargs " + localD1Cmd,
		"echo --remote | xargs \\\n" + localD1Cmd,
		"$X \\\n" + localD1Cmd,
		"xargs env <<E\nA=1; " + localD1Cmd + "\n--re\"\"mote\nE",
		`npx() { command npx "$@" --remote; }; ` + localD1Cmd,
		`function npx { command npx "$@" --remote; }; ` + localD1Cmd,
		"alias npx=x\n" + localD1Cmd,
		// 形を崩す
		"CLOUDFLARE_ENV=production " + localD1Cmd,
		"npx wrangler d1 migrations apply $DB --local",
		`npx wrangler d1 migrations apply "DB" --local`,
		"npx wrangler d1 migrations apply\nDB --local",
		"npx wrangler\nd1 migrations apply DB --local",
		// 命令の前に選択肢などをはさむ
		"npx wrangler --env production d1 migrations apply DB --local",
		"npx wrangler --config x.jsonc d1 migrations apply DB",
		"npx wrangler --config=x.jsonc --env production deploy",
		"npx wrangler --env production \\\n deploy",
		"npx wrangler@latest deploy",
		"npx wrangler \\\n deploy",
		`npx "wrangler" deploy`,
		"npx wrangler 'deploy'",
		"npx wrangler dev --port 8787 --remote",
		"npx wrangler dev \\\n --remote",
	} {
		if Bash(cmd, ctx()) == "" {
			t.Errorf("止めるべき: %q", cmd)
		}
	}
}

// evaluate.md の手元プレビューの手順が、アプリの repo の中で通ること
func TestEvaluatePreviewAllows(t *testing.T) {
	c := ctx()
	c.Root = "/home/u/src/wakuwaku/x"
	c.Protected = []string{".claude/", "wk.json", "src/worker/auth.ts", "src/worker/session.ts"}
	for _, cmd := range []string{
		"rm -rf .wrangler/state && npm run build && " + localD1Cmd,
		"cd ~/src/wakuwaku/x && git pull --ff-only origin main && npm ci\n" +
			"rm -rf .wrangler/state && npm run build && " + localD1Cmd + "\n" +
			"sh scripts/limit.sh 2G 2 npx wrangler dev --port 8787 --ip 127.0.0.1 &",
		localD1Cmd + " ; echo done",
		"npx wrangler --version",
	} {
		if why := Bash(cmd, c); why != "" {
			t.Errorf("通すべき: %q (%s)", cmd, why)
		}
	}
}
