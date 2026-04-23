package basic

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAddOne(t *testing.T) {

	// var (
	// 	input  = 1
	// 	output = 3
	// )

	// actual := AddOne(1)

	// if actual != output {
	// 	t.Errorf("Addont %d, input %d, acture %d", input, output, actual)
	// }

	assert.Equal(t, AddOne(2), 3, "Test")

}
