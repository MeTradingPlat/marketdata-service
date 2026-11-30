package main

// sweepOrderSteps son las fases del ciclo en el orden en que corren: el vivo
// primero y los barridos historicos despues, con el vivo arriba.
type sweepOrderSteps struct {
	liveRollout func() bool
	d1          func()
	beta        func()
	h1          func()
	m1          func() int
	prices      func(m1Saved int)
}

func runSweepOrder(s sweepOrderSteps) {
	if !s.liveRollout() {
		return
	}
	s.d1()
	s.beta()
	s.h1()
	s.prices(s.m1())
}

// shouldRefreshVolumeProfile omite el perfil de volumen si se pidio saltarlo
// o si el barrido M1 no escribio filas nuevas.
func shouldRefreshVolumeProfile(skip bool, m1Saved int) bool {
	return !skip && m1Saved > 0
}
