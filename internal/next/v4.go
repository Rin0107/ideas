package next

import (
	"fmt"
	"slices"

	"github.com/Rin0107/ideas/internal/role"
	"github.com/Rin0107/ideas/internal/state"
)

// decideTask は tick の実行 (v4) の次の段: 計画の task のうち、先の task が終わっていて、ブロックされていないものを 1 件。
// 評価・計画・修理は計画の実行 (毎日 1 回) がやる。ここでは考えない
func decideTask(s Snapshot) Action {
	for _, ap := range s.apps() {
		p := ap.Project
		if len(s.Cfg.Focus) > 0 && !s.Cfg.Focus.Has(p.Idea) || s.claimed(p) || ap.Tasks == nil || p.Verdict != "" {
			continue
		}
		if is, ok := doable(ap); ok {
			return Action{Phase: state.PhaseTask, Repo: p.Repo, Idea: p.Idea, Issue: is.Number, Issues: []int{is.Number}, Role: role.ForIssue(is.Labels),
				Reason: fmt.Sprintf("計画の task #%d", is.Number)}
		}
	}
	return Action{Phase: state.PhaseIdle, Reason: "できる task がない (残りはブロックか、先の task 待ち。次の計画を待つ)"}
}

// doable は、先の task が終わっていて、ブロックされていない計画の task のうち、番号の小さいもの。
func doable(ap App) (Issue, bool) {
	if ap.Tasks == nil {
		return Issue{}, false
	}
	open := map[int]bool{}
	for _, is := range ap.Issues {
		open[is.Number] = true
	}
	for _, is := range sorted(ap.Issues) {
		t := ap.Tasks.Get(is.Number)
		if t == nil || is.Blocked() || slices.ContainsFunc(t.After, func(n int) bool { return open[n] }) {
			continue
		}
		return is, true
	}
	return Issue{}, false
}

// decidePlan は計画の実行 (v4) が作りかけのアプリ 1 つで次にやる段: 評価 → 計画。
// 同じ夜に計画し直すのは、できる task がなくなったときだけ (2026-11-29 持ち主「4 つが動いて形になるところまでやりきって」:
// 夜のうちに task を終えたり、残りが全部ブロックになったりすると、次の正午まで工場が止まっていた)
func decidePlan(s Snapshot, ap App, a Action) Action {
	p := ap.Project
	if p.Status == state.Selected {
		a.Phase, a.Reason = state.PhaseSelect, "選定の途中 (repo・issue の作成) から再開"
		return a
	}
	if p.Verdict == "ship" || p.Verdict == "drop" {
		a.Phase, a.Reason = p.Verdict, "評価が "+p.Verdict
		return a
	}
	if p.Verdict == "iterate" {
		a.Phase, a.Reason = state.PhasePlan, "評価が iterate"
		return a
	}
	if _, ok := doable(ap); ok && p.Planned == state.PlanNight(s.Now) {
		a.Phase, a.Reason = state.PhaseIdle, "今夜の計画は作った (まだできる task がある)"
		return a
	}
	if p.Status == state.Building && p.Iteration == 0 && p.Planned == "" {
		a.Phase, a.Reason = state.PhasePlan, "最初の版の計画"
		return a
	}
	if p.Status != state.Evaluating && !progressed(ap) {
		a.Phase, a.Reason = state.PhaseIdle, "前の計画の task がまだ 1 件も終わっていない (評価しても前と同じ)"
		return a
	}
	a.Phase, a.Reason = state.PhaseEvaluate, "前の計画のあとを評価する"
	return a
}

// progressed は最新の計画の task のうち 1 件でも閉じたか。task がなければ (v3 から来た・計画が登録しなかった) 進んだとみなす。
// 2026-11-28: 夜に PC が止まって task が 0 件のまま評価すると、雛形のまま採点して drop しかねない
func progressed(ap App) bool {
	if ap.Tasks == nil || len(ap.Tasks.Tasks) == 0 {
		return true
	}
	last := ""
	for _, t := range ap.Tasks.Tasks {
		last = max(last, t.Plan)
	}
	open := map[int]bool{}
	for _, is := range ap.Issues {
		open[is.Number] = true
	}
	for _, t := range ap.Tasks.Tasks {
		if t.Plan == last && !open[t.Issue] {
			return true
		}
	}
	return false
}
