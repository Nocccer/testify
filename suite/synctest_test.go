//go:build go1.25

package suite

import (
	"testing"
	"time"
)

func TestSuiteSyncTest(t *testing.T) {
	t.Setenv("GODEBUG", "asynctimerchan=0") // since our go.mod says `go 1.17`
	Run(t, new(SuiteSyncTestWithSetupTest))
	Run(t, new(SuiteSyncTestWithSetupSuite))
	Run(t, new(SuiteSyncTestWithSubTest))
	Run(t, new(SuiteTestWithSyncTestSubTest))
	Run(t, new(SuiteTestWithSyncTestSubTest2))
}

type SuiteSyncTestWithSetupTest struct {
	Suite
	ticker *time.Ticker
}

func (s *SuiteSyncTestWithSetupTest) SetupTest() {
	s.ticker = time.NewTicker(time.Second)
}

func (s *SuiteSyncTestWithSetupTest) TestRealClock() {
	s.NotEqual(2000, time.Now().UTC().Year())
	start := time.Now()
	<-s.ticker.C
	s.InDelta(time.Second, time.Since(start), float64(time.Millisecond))
}

func (s *SuiteSyncTestWithSetupTest) SyncTestFakeClock() {
	s.Equal(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Now().UTC())
	<-s.ticker.C
	s.Equal(time.Date(2000, 1, 1, 0, 0, 1, 0, time.UTC), time.Now().UTC())
}

type SuiteSyncTestWithSetupSuite struct {
	Suite
	ticker *time.Ticker
}

func (s *SuiteSyncTestWithSetupSuite) SetupSuite() {
	s.ticker = time.NewTicker(time.Second)
}

// Fails because suite creates ticker outside of bubble
func (s *SuiteSyncTestWithSetupSuite) SyncTestFakeClock() {
	s.Equal(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Now().UTC())
	<-s.ticker.C
	s.Equal(time.Date(2000, 1, 1, 0, 0, 1, 0, time.UTC), time.Now().UTC())
}

type SuiteSyncTestWithSubTest struct {
	Suite
}

// Fails because with each subtest the bubble time is further processed
func (s *SuiteSyncTestWithSetupSuite) SyncTestSubTest() {
	tcases := []struct {
		name    string
		ticker  *time.Ticker
		expTime time.Time
	}{
		{
			name:    "wait one second",
			ticker:  time.NewTicker(time.Second),
			expTime: time.Date(2000, 1, 1, 0, 0, 1, 0, time.UTC),
		},
		{
			name:    "wait one minute",
			ticker:  time.NewTicker(time.Minute),
			expTime: time.Date(2000, 1, 1, 0, 1, 0, 0, time.UTC),
		},
		{
			name:    "wait one hour",
			ticker:  time.NewTicker(time.Minute),
			expTime: time.Date(2000, 1, 1, 1, 0, 0, 0, time.UTC),
		},
	}

	for _, tc := range tcases {
		s.Run(tc.name, func() {
			s.Equal(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Now().UTC())
			<-tc.ticker.C
			s.Equal(tc.expTime, time.Now().UTC())
		})
	}
}

type SuiteTestWithSyncTestSubTest struct {
	Suite
}

// Fails because ticker is created outside the bubble
func (s *SuiteTestWithSyncTestSubTest) TestSyncTestSubTest() {
	tcases := []struct {
		name    string
		ticker  *time.Ticker
		expTime time.Time
	}{
		{
			name:    "wait one second",
			ticker:  time.NewTicker(time.Second),
			expTime: time.Date(2000, 1, 1, 0, 0, 1, 0, time.UTC),
		},
		{
			name:    "wait one minute",
			ticker:  time.NewTicker(time.Minute),
			expTime: time.Date(2000, 1, 1, 0, 1, 0, 0, time.UTC),
		},
		{
			name:    "wait one hour",
			ticker:  time.NewTicker(time.Minute),
			expTime: time.Date(2000, 1, 1, 1, 0, 0, 0, time.UTC),
		},
	}

	for _, tc := range tcases {
		s.SyncTest(func() {
			s.Equal(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Now().UTC())
			<-tc.ticker.C
			s.Equal(tc.expTime, time.Now().UTC())
		})
	}
}

type SuiteTestWithSyncTestSubTest2 struct {
	Suite
	ticker *time.Ticker
}

func (s *SuiteTestWithSyncTestSubTest2) SetupSubTest() {
	s.ticker = time.NewTicker(time.Second)
}

// Works because each subtest create via SetupSubTest a new timer
func (s *SuiteTestWithSyncTestSubTest2) TestSyncTestSubTest() {
	tcases := []struct {
		name      string
		tickCount int
		expTime   time.Time
	}{
		{
			name:      "wait one second",
			tickCount: 1,
			expTime:   time.Date(2000, 1, 1, 0, 0, 1, 0, time.UTC),
		},
		{
			name:      "wait one minute",
			tickCount: 60,
			expTime:   time.Date(2000, 1, 1, 0, 1, 0, 0, time.UTC),
		},
		{
			name:      "wait one hour",
			tickCount: 3600,
			expTime:   time.Date(2000, 1, 1, 1, 0, 0, 0, time.UTC),
		},
	}

	for _, tc := range tcases {
		s.SyncTest(func() {
			s.Equal(time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), time.Now().UTC())
			for i := 0; i < tc.tickCount; i++ {
				<-s.ticker.C
			}
			s.Equal(tc.expTime, time.Now().UTC())
		})
	}
}
