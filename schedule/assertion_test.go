package schedule

import (
	. "github.com/smartystreets/goconvey/convey"
	"time"
)

func assertTickAfterDuration(schedule Scheduler, dur time.Duration, shouldTick bool) {
	hadTick := false
	select {
	case <-schedule.C():
		hadTick = true
	case ti := <-time.After(dur):
		if shouldTick {
			So(ti, ShouldBeNil)
		} else {
			So(ti, ShouldNotBeNil)
		}
	}
	So(hadTick, ShouldEqual, shouldTick)
}

func assertTicksAtSnapPoints(schedule Scheduler, expectedSnap, offset time.Duration, count int) {
	for i := 0; i < count; i++ {
		select {
		case ti := <-schedule.C():
			tt := time.Now()
			// Ensure the actual tick time isn't too far off
			So(tt.Sub(ti), ShouldAlmostEqual, 0, 10*time.Millisecond)
			// Ensure the time sent on channel is the exact nearest interval
			So(ti.String(), ShouldEqual, ti.Truncate(expectedSnap).Add(offset).String())
		case <-time.After((expectedSnap * 2) + offset):
			// If we didn't get a tick, fail the test
			So(false, ShouldBeTrue)
		}
	}
}

func assertTicksAtInterval(schedule Scheduler, expectedInterval time.Duration, count int) {
	for i := 0; i < count; i++ {
		tt := time.Now()
		select {
		case ti := <-schedule.C():
			So(time.Since(tt), ShouldAlmostEqual, expectedInterval, 10*time.Millisecond)
			So(time.Since(ti), ShouldAlmostEqual, 0, 10*time.Millisecond)
		case <-time.After(expectedInterval * 2):
			// If we didn't get a tick, fail the test
			So(false, ShouldBeTrue)
		}
	}
}

func assertSingleTickAfterDuration(schedule Scheduler, expectedInterval time.Duration) {
	tt := time.Now()
	select {
	case ti := <-schedule.C():
		So(time.Since(tt), ShouldAlmostEqual, expectedInterval, 10*time.Millisecond)
		So(time.Since(ti), ShouldAlmostEqual, 0, 10*time.Millisecond)
	case <-time.After(expectedInterval * 2):
		// If we didn't get a tick, fail the test
		So(false, ShouldBeTrue)
	}
}
