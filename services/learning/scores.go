package main

import "math"

// Weighted-score rules, ported from src/lib/progress.ts
// (SCORE_WEIGHTS / PASS_MARK in src/lib/site.ts): exercises 20,
// quizzes 15, project 35, exam 30; pass at 70.
//
// ComputeScore returns the weighted total rounded to 2 decimal
// places and whether the score passes. The pass comparison uses the
// UNROUNDED total, exactly as progress.ts does (there `passed` is
// computed from the raw weightedTotal while the returned total is
// rounded) — so a raw 69.996 rounds to 70.00 but does not pass.
//
// Probe from the plan: 80/70/90/60 → 76, pass.
func ComputeScore(c ScoreComponents) (weightedTotal float64, passed bool) {
	raw := (c.Exercises*20 + c.Quizzes*15 + c.Project*35 + c.Exam*30) / 100
	return math.Round(raw*100) / 100, raw >= 70
}
