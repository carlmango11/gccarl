package semantic

import (
	"github.com/carlmango11/gccarl/gccarl/generated/cparser"
	"github.com/carlmango11/gccarl/gccarl/tokens"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestTypedefBucketAST(t *testing.T) {
	for _, text := range []string{
		"typedef int Foo; int main() { Foo value; return 0; }",
		"typedef int *Foo; int main() { Foo value; return 0; }",
		"typedef int Foo[2]; int main() { Foo value; return 0; }",
	} {
		tree, err := cparser.Parse(tokens.NewReader(cparser.TokenDefinitions, text))
		require.NoError(t, err)

		_, err = Build(tree)
		require.NoError(t, err)
	}
}
