package trueskill

import "math"

// NormPDF returns the standard normal probability density function value at x.
// φ(x) = exp(-x²/2) / √(2π)
func NormPDF(x float64) float64 {
	return math.Exp(-0.5*x*x) / math.Sqrt(2*math.Pi)
}

// NormCDF returns the standard normal cumulative distribution function value at x.
// Φ(x) = ½ · erfc(-x / √2)
func NormCDF(x float64) float64 {
	return 0.5 * math.Erfc(-x/math.Sqrt2)
}

// VFunction computes v(x) = φ(x) / Φ(x), the expected value of a
// right-truncated standard normal distribution.
func VFunction(x float64) float64 {
	cdf := NormCDF(x)
	// Guard against extremely small CDF values
	if cdf < 1e-10 {
		if x < 0 {
			return -x // approximate for large negative x
		}
		return x // approximate for large positive x
	}
	return NormPDF(x) / cdf
}

// WFunction computes w(x) = v(x) · (v(x) + x), the variance of a
// right-truncated standard normal distribution.
func WFunction(x float64) float64 {
	v := VFunction(x)
	return v * (v + x)
}

// UpdateRating performs a single TrueSkill Bayesian update for a student
// on one knowledge point.
//
// Parameters:
//   - mu: current skill estimate (μ)
//   - sigma: current skill uncertainty (σ)
//   - outcome: +1.0 for correct answer, -1.0 for wrong answer
//   - beta: performance variance (default 16.5)
//   - tau: dynamics factor to prevent sigma from collapsing to 0 (default 0.33)
//   - muQ: fixed difficulty of the question (default 100.0)
//   - sigmaQ: uncertainty of question difficulty (default 0.0)
//
// Returns (muNew, sigmaNew).
func UpdateRating(mu, sigma, outcome, beta, tau, muQ, sigmaQ float64) (float64, float64) {
	// c = √(2β² + σ² + σQ²)
	c := math.Sqrt(2*beta*beta + sigma*sigma + sigmaQ*sigmaQ)

	// t = outcome * (μ - μQ) / c
	t := outcome * (mu - muQ) / c

	// Clamp t to avoid numerical issues
	if t > 5.0 {
		t = 5.0
	} else if t < -5.0 {
		t = -5.0
	}

	v := VFunction(t)
	w := WFunction(t)

	// μ_new = μ + outcome * (σ²/c) * v
	muNew := mu + outcome*(sigma*sigma/c)*v

	// σ²_new = σ² * [1 - (σ²/c²) * w] + τ²
	sigmaSqRatio := (sigma * sigma) / (c * c)
	sigmaSqNew := sigma*sigma*(1-sigmaSqRatio*w) + tau*tau

	// Ensure sigma doesn't go below a minimum threshold
	if sigmaSqNew < 1.0 {
		sigmaSqNew = 1.0
	}

	sigmaNew := math.Sqrt(sigmaSqNew)

	return muNew, sigmaNew
}
