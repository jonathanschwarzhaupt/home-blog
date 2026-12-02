package ui

import "embed"

// Files holds everything the binary serves as-is: ui/static, and the
// runtime part of Eigen UI (its CSS, JS and icons). Eigen's docs/,
// examples/ and blocks/ are reference material and stay out of the binary.
//
//go:embed static eigen/*.css eigen/eigen.js eigen/components eigen/icons
var Files embed.FS
