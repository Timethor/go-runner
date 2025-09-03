package schedule

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"testing"
	"time"
)

// TestDurationWithErrInterval is the standard interval for this test suite
var TestDurationWithErrInterval = 250 * time.Millisecond

// TestDurationWithErrErrorInterval is the error interval for the test suite
var TestDurationWithErrErrorInterval = 50 * time.Millisecond

// TestDurationWithErr_New tests the creation of a new DurationWithErr schedule
func TestDurationWithErr_New(t *testing.T) {
	Convey("When creating a new DurationWithErr with an zero interval", t, func() {
		schedule := NewDurationWithErr(0, TestDurationWithErrErrorInterval)
		Convey("It should return a nil channel", func() {
			So(schedule.C(), ShouldBeNil)
		})
		Convey("It should have a zero internal tick rate", func() {
			dur, ok := schedule.(*DurationWithErr)
			So(ok, ShouldBeTrue)
			So(dur.TickRate(), ShouldEqual, 0)
		})
	})
	Convey("When creating a new DurationWithErr with an non-zero interval", t, func() {
		schedule := NewDurationWithErr(TestDurationWithErrInterval, TestDurationWithErrErrorInterval)
		Convey("It should return a ticker channel", func() {
			So(schedule.C(), ShouldNotBeNil)
		})
		Convey("It should have an internal tick rate matching the correct value", func() {
			dur, ok := schedule.(*DurationWithErr)
			So(ok, ShouldBeTrue)
			So(dur.TickRate(), ShouldEqual, TestDurationWithErrInterval)
		})
	})
}

// TestDurationWithErr_NewWithOffset tests the creation of a new DurationWithErr schedule with an offset
func TestDurationWithErr_Descriptor(t *testing.T) {
	Convey("Given a DurationWithErr with an zero interval", t, func() {
		schedule := NewDurationWithErr(0, TestDurationWithErrErrorInterval)
		Convey("The schedule self describes", func() {
			So(schedule.Descriptor(), ShouldEqual, "No active schedule")
		})
	})
	Convey("Given a DurationWithErr with an non-zero interval", t, func() {
		schedule := NewDurationWithErr(TestDurationWithErrInterval, TestDurationWithErrErrorInterval)
		Convey("The schedule self describes", func() {
			So(schedule.Descriptor(), ShouldStartWith, fmt.Sprintf("Every %s", TestDurationWithErrInterval.String()))
		})
	})
}

// TestDurationWithErr_Stop tests the stopping of a DurationWithErr schedule
func TestDurationWithErr_Stop(t *testing.T) {
	Convey("Given a DurationWithErr with an non-zero interval", t, func() {
		schedule := NewDurationWithErr(TestDurationWithErrInterval, TestDurationWithErrErrorInterval)
		Convey("upon stopping", func() {
			schedule.Stop()
			assertTickAfterDuration(schedule, TestDurationWithErrInterval*2, false)
		})
	})
}

// TestDurationWithErr_SetTickRate tests the setting of the tick rate for a DurationWithErr schedule
func TestDurationWithErr_SetTickRate(t *testing.T) {
	Convey("Given a DurationWithErr with an zero interval", t, func() {
		schedule := NewDurationWithErr(0, TestDurationWithErrErrorInterval)
		dur, _ := schedule.(*DurationWithErr)

		Convey("and setting the tick rate", func() {
			dur.SetTickRate(TestDurationWithErrInterval)
			Convey("should correctly record the tick rate", func() {
				So(dur.TickRate(), ShouldEqual, TestDurationWithErrInterval)
			})
			Convey("should correctly setup the ticker channel", func() {
				So(dur.C(), ShouldNotBeNil)
				assertTicksAtInterval(schedule, TestDurationWithErrInterval, 3)
			})
		})
	})
	Convey("Given a DurationWithErr with an non-zero interval", t, func() {
		schedule := NewDurationWithErr(TestDurationWithErrInterval, TestDurationWithErrErrorInterval)
		dur, _ := schedule.(*DurationWithErr)

		Convey("when setting the tick rate to zero", func() {
			dur.SetTickRate(0)
			Convey("it should now return nil due to zero tick rate", func() {
				So(dur.C(), ShouldBeNil)
			})
		})
		Convey("when setting the tick rate to a non-zero", func() {
			dur.SetTickRate(TestDurationWithErrInterval / 2)
			Convey("it should reset the existing ticker", func() {
				So(dur.TickRate(), ShouldEqual, TestDurationWithErrInterval/2)
			})
			Convey("should tick at the new interval", func() {
				assertTicksAtInterval(schedule, TestDurationWithErrInterval/2, 3)
			})
		})
	})
}

// TestDurationWithErr_SetError tests the setting of the error state for a DurationWithErr schedule
func TestDurationWithErr_SetError(t *testing.T) {
	Convey("Given a DurationWithErr with an zero interval", t, func() {
		schedule := NewDurationWithErr(0, TestDurationWithErrErrorInterval)
		dur, _ := schedule.(*DurationWithErr)

		Convey("setting the error state to true", func() {
			dur.SetError(true)
			Convey("should correctly setup the ticker channel", func() {
				So(dur.C(), ShouldNotBeNil)
				assertTicksAtInterval(schedule, TestDurationWithErrErrorInterval, 3)
			})
		})
	})
	Convey("Given a DurationWithErr with an non-zero interval", t, func() {
		schedule := NewDurationWithErr(TestDurationWithErrInterval, TestDurationWithErrErrorInterval)
		dur, _ := schedule.(*DurationWithErr)

		Convey("when setting the error to true", func() {
			dur.SetError(true)
			Convey("should correctly reset the ticker channel to the error rate", func() {
				So(dur.C(), ShouldNotBeNil)
				assertTicksAtInterval(schedule, TestDurationWithErrErrorInterval, 3)
			})
			Convey("then setting the error to back to false", func() {
				dur.SetError(false)
				Convey("should correctly reset the ticker channel to the non-error rate", func() {
					So(dur.C(), ShouldNotBeNil)
					assertTicksAtInterval(schedule, TestDurationWithErrInterval, 3)
				})
			})
		})
		Convey("when setting the error to false", func() {
			dur.SetError(false)
			Convey("should correctly reset the ticker channel to the non-error rate", func() {
				So(dur.C(), ShouldNotBeNil)
				assertTicksAtInterval(schedule, TestDurationWithErrInterval, 3)
			})
		})
	})
	Convey("Given a DurationWithErr with an non-zero interval & zero error interval", t, func() {
		schedule := NewDurationWithErr(TestDurationWithErrInterval, 0)
		dur, _ := schedule.(*DurationWithErr)

		Convey("when setting the error to true", func() {
			dur.SetError(true)
			Convey("should correctly stop the ticker channel", func() {
				So(dur.C(), ShouldBeNil)
			})
		})
		Convey("when setting the error to false", func() {
			dur.SetError(false)
			Convey("should correctly reset the ticker channel to the non-error rate", func() {
				So(dur.C(), ShouldNotBeNil)
				assertTicksAtInterval(schedule, TestDurationWithErrInterval, 3)
			})
		})
	})
}
