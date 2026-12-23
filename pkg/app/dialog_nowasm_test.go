//go:build !wasm

package app

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDialogsNonWasm(t *testing.T) {
	t.Run("Confirm", func(t *testing.T) {
		var confirmed bool
		require.NotPanics(t, func() {
			confirmed = Confirm("Delete files?")
		})
		require.False(t, confirmed)
	})
	t.Run("Confirmf", func(t *testing.T) {
		var confirmed bool
		require.NotPanics(t, func() {
			confirmed = Confirmf("Delete %d files from %s?", 3, "photos")
		})
		require.False(t, confirmed)
	})
	t.Run("Alert", func(t *testing.T) {
		require.NotPanics(t, func() {
			Alert("Files saved.")
		})
	})
	t.Run("Alertf", func(t *testing.T) {
		require.NotPanics(t, func() {
			Alertf("Saved %d files to %s.", 3, "photos")
		})
	})
}
