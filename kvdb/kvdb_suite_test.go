package kvdb_test

import (
	"testing"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

func TestKvdb(t *testing.T) {
	RegisterFailHandler(Fail)
	RunSpecs(t, "Kvdb Suite")
}
