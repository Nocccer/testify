//go:build go1.25

package suite

import (
	"testing"
	"testing/synctest"
)

// SyncTest executes subtest in a new [synctest] bubble.
func (suite *Suite) SyncTest(subtest func()) {
	oldT := suite.T()
	synctest.Test(oldT, func(t *testing.T) {
		suite.SetT(t)
		defer suite.SetT(oldT)

		defer recoverAndFailOnPanic(t)

		if setupSubTest, ok := suite.s.(SetupSubTest); ok {
			setupSubTest.SetupSubTest()
		}

		if tearDownSubTest, ok := suite.s.(TearDownSubTest); ok {
			defer tearDownSubTest.TearDownSubTest()
		}

		subtest()
	})
}
