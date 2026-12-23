package app

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConfirm(t *testing.T) {
	for _, test := range []struct {
		name    string
		call    func() bool
		message string
	}{
		{
			name:    "plain",
			call:    func() bool { return Confirm("Delete 100% of files?") },
			message: "Delete 100% of files?",
		},
		{
			name: "empty",
			call: func() bool { return Confirm("") },
		},
		{
			name:    "formatted",
			call:    func() bool { return Confirmf("Delete %d files from %s?", 3, "photos") },
			message: "Delete 3 files from photos?",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, confirmed := range []bool{true, false} {
				name := "canceled"
				if confirmed {
					name = "confirmed"
				}

				t.Run(name, func(t *testing.T) {
					var calls [][]Value
					callback := FuncOf(func(_ Value, args []Value) any {
						calls = append(calls, args)
						return confirmed
					})

					previous := Window().Get("confirm")
					Window().Set("confirm", callback)
					t.Cleanup(func() {
						Window().Set("confirm", previous)
						callback.Release()
					})

					require.Equal(t, confirmed, test.call())
					require.Len(t, calls, 1)
					require.Len(t, calls[0], 1)
					require.Equal(t, test.message, calls[0][0].String())
				})
			}
		})
	}
}

func TestAlert(t *testing.T) {
	for _, test := range []struct {
		name    string
		call    func()
		message string
	}{
		{
			name:    "plain",
			call:    func() { Alert("100% complete") },
			message: "100% complete",
		},
		{
			name: "empty",
			call: func() { Alert("") },
		},
		{
			name:    "formatted",
			call:    func() { Alertf("Saved %d files to %s.", 3, "photos") },
			message: "Saved 3 files to photos.",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			var calls [][]Value
			callback := FuncOf(func(_ Value, args []Value) any {
				calls = append(calls, args)
				return nil
			})

			previous := Window().Get("alert")
			Window().Set("alert", callback)
			t.Cleanup(func() {
				Window().Set("alert", previous)
				callback.Release()
			})

			test.call()
			require.Len(t, calls, 1)
			require.Len(t, calls[0], 1)
			require.Equal(t, test.message, calls[0][0].String())
		})
	}
}
