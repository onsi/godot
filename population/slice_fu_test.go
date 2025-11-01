package population_test

import (
	. "github.com/onsi/ginkgo/v2"
	"github.com/onsi/godot/population"
	. "github.com/onsi/gomega"
)

var _ = Describe("SliceFu", func() {
	It("can sort and dedupe slices", func() {
		Ω(population.SortAndDedupe([]int{
			10, 3, 1, 2, 3, 1, 5, 5, 5, 2, 3, 1, 3, 0, 2, 6, 2, 0, 3, 5, 10, 3, 7,
		})).Should(Equal([]int{0, 1, 2, 3, 5, 6, 7, 10}))
	})
})
