//go:build mage

// Package main holds the mage targets. The ci targets come from project-standards.
package main

import (
	// mage:import ci
	_ "github.com/dmikalova/project-standards/ci"
)
