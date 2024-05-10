package kernel

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNode(t *testing.T) {
	require := require.New(t)

	mn := NewMixinNetwork("https://kernel.mixin.dev")
	nodes, err := mn.ListAllNodes()
	require.Nil(err)
	require.True(len(nodes) > 10)
	node := nodes[0]
	require.Equal("009234939f0f8f9495f611c713ec61358262ecf6ec742671addfcce5350c1d23", node.ID)

	round, err := mn.GetRoundByHash("298ad6c7660919d304772d477f2a7f6f41fa4478e4923d9757cc3837872c27ed")
	require.Nil(err)
	require.NotNil(round)
	require.Equal("298ad6c7660919d304772d477f2a7f6f41fa4478e4923d9757cc3837872c27ed", round.Node)
	require.Equal("298ad6c7660919d304772d477f2a7f6f41fa4478e4923d9757cc3837872c27ed", round.Hash)
}
