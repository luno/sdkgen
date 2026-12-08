package php

import (
	"testing"

	"github.com/luno/sdkgen/clientgen"
)

func TestTypenameArrayInComment(t *testing.T) {
	array := func(elem clientgen.Type) clientgen.Type {
		return clientgen.Type{
			Kind:       clientgen.KindArray,
			ArrayProps: &clientgen.ArrayProps{Type: elem},
		}
	}

	tcs := []struct {
		name      string
		typ       clientgen.Type
		inComment bool
		expOutput string
	}{
		{
			name:      "string elements stay scalar",
			typ:       array(clientgen.Type{Kind: clientgen.KindString}),
			inComment: true,
			expOutput: "string[]",
		},
		{
			name:      "enum elements are strings",
			typ:       array(clientgen.Type{Kind: clientgen.KindEnum, Name: "AccountType"}),
			inComment: true,
			expOutput: "string[]",
		},
		{
			name:      "integer elements stay scalar",
			typ:       array(clientgen.Type{Kind: clientgen.KindInteger}),
			inComment: true,
			expOutput: "int[]",
		},
		{
			name:      "struct elements are namespaced",
			typ:       array(clientgen.Type{Kind: clientgen.KindStruct, Name: "LinkedUser"}),
			inComment: true,
			expOutput: "\\Luno\\Types\\LinkedUser[]",
		},
		{
			name:      "arrays outside comments are plain arrays",
			typ:       array(clientgen.Type{Kind: clientgen.KindString}),
			inComment: false,
			expOutput: "array",
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(t *testing.T) {
			if actual := typename(tc.typ, tc.inComment); actual != tc.expOutput {
				t.Errorf("typename() = %q, want %q", actual, tc.expOutput)
			}
		})
	}
}
