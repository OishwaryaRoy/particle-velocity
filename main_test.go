package main

import "testing"

//TestParticleVelocityWithNoChange tests a particle which stays in place
func TestParticleVelocityWithNoChange(t *testing.T) {

	answer := particleVelocity([]int{7, 7, 7, 7})

	if answer != 3 {
		t.Errorf("Answer was incorrect, got: %d, want: %d.", answer, 3)
	}
}

//TestUnstableParticleVelocity tests a particle with different velocities between measurements
func TestUnstableParticleVelocity(t *testing.T) {

	answer := particleVelocity([]int{1, 1, 2, 5, 7})

	if answer != 0 {
		t.Errorf("Answer was incorrect, got: %d, want: %d.", answer, 0)
	}
}

//TestParticleVelocityWithNegativeValue tests a particle with negative positions
func TestParticleVelocityWithNegativeValue(t *testing.T) {

	answer := particleVelocity([]int{3, -1, -5, -9})

	if answer != 3 {
		t.Errorf("Answer was incorrect, got: %d, want: %d.", answer, 3)
	}
}

//TestParticleVelocityWithLessThanThreeValues tests a particle with less than three measurements
func TestParticleVelocityWithLessThanThreeValues(t *testing.T) {

	answer := particleVelocity([]int{0, 1})

	if answer != 0 {
		t.Errorf("Answer was incorrect, got: %d, want: %d.", answer, 0)
	}
}

//TestParticleVelocity tests a particle with variable measurements
func TestParticleVelocity(t *testing.T) {

	answer := particleVelocity([]int{-1, 1, 3, 3, 3, 2, 3, 2, 1, 0})

	if answer != 5 {
		t.Errorf("Answer was incorrect, got: %d, want: %d.", answer, 5)
	}
}