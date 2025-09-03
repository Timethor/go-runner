package schedule

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"testing"
	"time"
)

// TestDurationInterval is the standard interval for this test suite
var TestDurationInterval = 250 * time.Millisecond

// TestDuration_New tests the creation of a new Duration schedule
func TestDuration_New(t *testing.T) {
	Convey("When creating a new Duration with an zero interval", t, func() {
		schedule := NewDuration(0)
		Convey("It should return a nil channel", func() {
			So(schedule.C(), ShouldBeNil)
		})
		Convey("It should have a zero internal tick rate", func() {
			dur, ok := schedule.(*Duration)
			So(ok, ShouldBeTrue)
			So(dur.TickRate(), ShouldEqual, 0)
		})
	})
	Convey("When creating a new Duration with an non-zero interval", t, func() {
		schedule := NewDuration(TestDurationInterval)
		Convey("It should return a ticker channel", func() {
			So(schedule.C(), ShouldNotBeNil)
			_, ok := <-schedule.C()
			So(ok, ShouldBeTrue)
		})
		Convey("It should have an internal tick rate matching the correct value", func() {
			dur, ok := schedule.(*Duration)
			So(ok, ShouldBeTrue)
			So(dur.TickRate(), ShouldEqual, TestDurationInterval)
		})
	})
}

// TestDuration_Descriptor tests the self-describing nature of the Duration schedule
func TestDuration_Descriptor(t *testing.T) {
	Convey("Given a Duration with an zero interval", t, func() {
		schedule := NewDuration(0)
		Convey("The schedule self describes", func() {
			So(schedule.Descriptor(), ShouldEqual, "No active schedule")
		})
	})
	Convey("Given a Duration with an non-zero interval", t, func() {
		schedule := NewDuration(TestDurationInterval)
		Convey("The schedule self describes", func() {
			So(schedule.Descriptor(), ShouldEqual, fmt.Sprintf("Every %s", TestDurationInterval.String()))
		})
	})
}

// TestDuration_Stop tests the stopping of a Duration schedule
func TestDuration_Stop(t *testing.T) {
	Convey("Given a Duration with an non-zero interval", t, func() {
		schedule := NewDuration(TestDurationInterval)
		Convey("upon stopping", func() {
			schedule.Stop()
			assertTickAfterDuration(schedule, TestDurationInterval*2, false)
		})
	})
}

// TestDuration_Activate tests the activation of a Duration schedule
func TestDuration_SetTickRate(t *testing.T) {
	Convey("Given a Duration with an zero interval", t, func() {
		schedule := NewDuration(0)
		Convey("and setting the tick rate", func() {
			dur, _ := schedule.(*Duration)
			dur.SetTickRate(TestDurationInterval)
			Convey("should correctly record the tick rate", func() {
				So(dur.TickRate(), ShouldEqual, TestDurationInterval)
			})
			Convey("should correctly setup the ticker channel", func() {
				So(dur.C(), ShouldNotBeNil)
				assertTicksAtInterval(schedule, TestDurationInterval, 3)
			})
		})
	})
	Convey("Given a Duration with an non-zero interval", t, func() {
		schedule := NewDuration(TestDurationInterval)

		Convey("when setting the tick rate to zero", func() {
			dur, _ := schedule.(*Duration)
			dur.SetTickRate(0)
			Convey("it should now return nil due to zero tick rate", func() {
				So(dur.C(), ShouldBeNil)
			})
		})
		Convey("when setting the tick rate to a non-zero", func() {
			dur, _ := schedule.(*Duration)
			dur.SetTickRate(TestDurationInterval / 2)
			Convey("it should reset the existing ticker", func() {
				So(dur.TickRate(), ShouldEqual, TestDurationInterval/2)
			})
			Convey("should tick at the new interval", func() {
				assertTicksAtInterval(schedule, TestDurationInterval/2, 3)
			})
		})
	})
}
