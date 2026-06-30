package trueskill

import (
	"math"
	"testing"
)

func TestNormPDF(t *testing.T) {
	// φ(0) = 1/√(2π) ≈ 0.3989
	got := NormPDF(0)
	want := 0.398942280
	if math.Abs(got-want) > 0.0001 {
		t.Errorf("NormPDF(0) = %v, want %v", got, want)
	}

	// φ(1) ≈ 0.2420
	got = NormPDF(1)
	want = 0.241970725
	if math.Abs(got-want) > 0.0001 {
		t.Errorf("NormPDF(1) = %v, want %v", got, want)
	}
}

func TestNormCDF(t *testing.T) {
	// Φ(0) = 0.5
	got := NormCDF(0)
	if math.Abs(got-0.5) > 0.0001 {
		t.Errorf("NormCDF(0) = %v, want 0.5", got)
	}

	// Φ(1) ≈ 0.8413
	got = NormCDF(1)
	want := 0.841344746
	if math.Abs(got-want) > 0.0001 {
		t.Errorf("NormCDF(1) = %v, want %v", got, want)
	}
}

func TestUpdateRating_CorrectAnswer(t *testing.T) {
	// Student starts at mu=100, sigma=33, answers correctly
	// μ should increase, σ should decrease
	muNew, sigmaNew := UpdateRating(100.0, 33.0, +1.0, 16.5, 0.33, 100.0, 0.0)

	if muNew <= 100.0 {
		t.Errorf("mu should increase after correct answer, got mu=%v", muNew)
	}
	if sigmaNew >= 33.0 {
		t.Errorf("sigma should decrease after any answer, got sigma=%v", sigmaNew)
	}
	t.Logf("Correct answer: mu=100.0→%v, sigma=33.0→%v", muNew, sigmaNew)
}

func TestUpdateRating_WrongAnswer(t *testing.T) {
	// Student starts at mu=100, sigma=33, answers wrong
	// μ should decrease, σ should decrease
	muNew, sigmaNew := UpdateRating(100.0, 33.0, -1.0, 16.5, 0.33, 100.0, 0.0)

	if muNew >= 100.0 {
		t.Errorf("mu should decrease after wrong answer, got mu=%v", muNew)
	}
	if sigmaNew >= 33.0 {
		t.Errorf("sigma should decrease after any answer, got sigma=%v", sigmaNew)
	}
	t.Logf("Wrong answer: mu=100.0→%v, sigma=33.0→%v", muNew, sigmaNew)
}

func TestUpdateRating_SigmaNeverGoesToZero(t *testing.T) {
	mu := 100.0
	sigma := 33.0

	for i := 0; i < 1000; i++ {
		mu, sigma = UpdateRating(mu, sigma, +1.0, 16.5, 0.33, 100.0, 0.0)
	}

	if sigma < 0.5 {
		t.Errorf("sigma should not approach 0 thanks to tau, got sigma=%v", sigma)
	}
	t.Logf("After 1000 correct answers: mu=%v, sigma=%v", mu, sigma)
}

func TestUpdateRating_ConsistentBehavior(t *testing.T) {
	// Stronger student (higher mu) should get smaller mu increase for a correct answer
	// Weaker student (lower mu) should get larger mu increase for a correct answer

	muStrong := 150.0
	muWeak := 70.0
	sigma := 20.0

	muStrongNew, _ := UpdateRating(muStrong, sigma, +1.0, 16.5, 0.33, 100.0, 0.0)
	muWeakNew, _ := UpdateRating(muWeak, sigma, +1.0, 16.5, 0.33, 100.0, 0.0)

	strongDelta := muStrongNew - muStrong
	weakDelta := muWeakNew - muWeak

	if weakDelta <= strongDelta {
		t.Errorf("weak student (mu=70) should gain more than strong student (mu=150): "+
			"weak_delta=%v, strong_delta=%v", weakDelta, strongDelta)
	}
	t.Logf("Strong delta: %v, Weak delta: %v", strongDelta, weakDelta)
}
