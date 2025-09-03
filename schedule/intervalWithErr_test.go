package schedule

import (
	"fmt"
	. "github.com/smartystreets/goconvey/convey"
	"testing"
	"time"
)

// TestNearestIntervalWithErr is the standard interval for this test suite
var TestNearestIntervalWithErrInterval = 250 * time.Millisecond

// TestNearestIntervalWithErrErrorInterval is the error interval for the test suite
var TestNearestIntervalWithErrErrorInterval = 50 * time.Millisecond

// TestNearestIntervalWithErrOffset is the scheduler offset for the test suite
var TestNearestIntervalWithErrOffset = 100 * time.Millisecond

// TestNearestIntervalWithErr_New tests the creation of a new NearestIntervalWithErr schedule
func TestNearestIntervalWithErr_New(t *testing.T) {
	Convey("When creating a new NearestIntervalWithErr with an zero interval", t, func() {
		schedule := NewNearestIntervalWithErr(0, TestNearestIntervalWithErrErrorInterval)
		Convey("It should return a nil channel", func() {
			So(schedule.C(), ShouldBeNil)
		})
	})
	Convey("When creating a new NearestIntervalWithErr with an non-zero interval", t, func() {
		schedule := NewNearestIntervalWithErr(TestNearestIntervalWithErrInterval, TestNearestIntervalWithErrErrorInterval)
		Convey("It should return a ticker channel", func() {
			So(schedule.C(), ShouldNotBeNil)
		})
		Convey("It should return tick after some time", func() {
			assertTickAfterDuration(schedule, TestNearestIntervalWithErrInterval*2, true)
		})
	})
}

// TestNearestIntervalWithErr_NewWithOffset tests the creation of a new NearestIntervalWithErr schedule with an offset
func TestNearestIntervalWithErr_NewWithOffset(t *testing.T) {
	Convey("When creating a new NearestIntervalWithErr with an zero interval and offset", t, func() {
		schedule := NewNearestIntervalWithErrWithOffset(0, TestNearestIntervalWithErrErrorInterval, 0)
		Convey("It should return a nil channel", func() {
			So(schedule.C(), ShouldBeNil)
		})
	})
	Convey("When creating a new NearestIntervalWithErr with an non-zero interval and offset", t, func() {
		schedule := NewNearestIntervalWithErrWithOffset(TestNearestIntervalWithErrInterval, TestNearestIntervalWithErrErrorInterval, TestNearestIntervalWithErrOffset)
		Convey("It should return a ticker channel", func() {
			So(schedule.C(), ShouldNotBeNil)
		})
		Convey("It should return tick after some time", func() {
			assertTickAfterDuration(schedule, TestNearestIntervalWithErrInterval*2, true)
		})
	})
}

// TestNearestIntervalWithErr_Descriptor tests the self-describing nature of the NearestIntervalWithErr schedule
func TestNearestIntervalWithErr_Descriptor(t *testing.T) {
	Convey("Given a NearestIntervalWithErr with an zero interval", t, func() {
		schedule := NewNearestIntervalWithErr(0, TestNearestIntervalWithErrErrorInterval)
		Convey("The schedule self describes", func() {
			So(schedule.Descriptor(), ShouldEqual, "No active schedule")
		})
	})
	Convey("Given a NearestIntervalWithErr with an non-zero interval", t, func() {
		schedule := NewNearestIntervalWithErr(TestNearestIntervalWithErrInterval, TestNearestIntervalWithErrErrorInterval)
		Convey("The schedule self describes", func() {
			So(schedule.Descriptor(), ShouldStartWith, fmt.Sprintf("Every nearest %s,", TestNearestIntervalWithErrInterval.String()))
		})
	})
	Convey("Given a NearestIntervalWithErr with an non-zero interval and offset", t, func() {
		o := 100 * time.Millisecond
		schedule := NewNearestIntervalWithErrWithOffset(TestNearestIntervalWithErrInterval, TestNearestIntervalWithErrErrorInterval, o)
		Convey("The schedule self describes", func() {
			So(schedule.Descriptor(), ShouldStartWith, fmt.Sprintf("Every nearest %s plus %s", TestNearestIntervalWithErrInterval.String(), o.String()))
		})
	})
}

// TestNearestIntervalWithErr_Stop tests the stopping of a NearestIntervalWithErr schedule
func TestNearestIntervalWithErr_Stop(t *testing.T) {
	Convey("Given a NearestIntervalWithErr with an non-zero interval", t, func() {
		schedule := NewNearestIntervalWithErr(TestNearestIntervalWithErrInterval, TestNearestIntervalWithErrErrorInterval)
		Convey("upon stopping", func() {
			schedule.Stop()
			assertTickAfterDuration(schedule, TestNearestIntervalWithErrInterval*2, false)
		})
	})
}

// TestNearestIntervalWithErr_C tests the channel of a NearestIntervalWithErr schedule
func TestNearestIntervalWithErr_C(t *testing.T) {
	Convey("Given a NearestIntervalWithErr with an non-zero interval", t, func() {
		schedule := NewNearestIntervalWithErr(TestNearestIntervalWithErrInterval, TestNearestIntervalWithErrErrorInterval)
		Convey("when listening to channel", func() {
			Convey("we get ticks snapping to nearest interval", func() {
				ni, _ := schedule.(*NearestIntervalWithErr)
				assertTicksAtSnapPoints(schedule, ni.interval, ni.offset, 3)
			})
		})
	})
	Convey("Given a NearestIntervalWithErr with an non-zero interval and offset", t, func() {
		schedule := NewNearestIntervalWithErrWithOffset(TestNearestIntervalWithErrInterval, TestNearestIntervalWithErrErrorInterval, TestNearestIntervalWithErrOffset)
		Convey("when listening to channel", func() {
			Convey("we get ticks snapping to nearest interval, plus offset", func() {
				ni, _ := schedule.(*NearestIntervalWithErr)
				assertTicksAtSnapPoints(schedule, ni.interval, ni.offset, 3)
			})
		})
	})
}

// TestNearestIntervalWithErr_SetError tests the setting of the error state of a NearestIntervalWithErr schedule
func TestNearestIntervalWithErr_SetError(t *testing.T) {
	Convey("Given a NearestIntervalWithErr with an zero interval", t, func() {
		schedule := NewNearestIntervalWithErr(0, TestNearestIntervalWithErrErrorInterval)
		Convey("setting the error state to true", func() {
			ni, _ := schedule.(*NearestIntervalWithErr)
			ni.SetError(true)
			Convey("should correctly set the Error value", func() {
				So(ni.Error(), ShouldBeTrue)
			})
			Convey("should correctly setup the ticker channel", func() {
				So(ni.C(), ShouldNotBeNil)
				assertSingleTickAfterDuration(schedule, TestNearestIntervalWithErrErrorInterval)
				// And then not again
				assertTickAfterDuration(schedule, TestNearestIntervalWithErrErrorInterval*2, false)
			})
		})
	})
	Convey("Given a NearestIntervalWithErr with an non-zero interval", t, func() {
		schedule := NewNearestIntervalWithErr(TestNearestIntervalWithErrInterval, TestNearestIntervalWithErrErrorInterval)

		Convey("setting the error state to true", func() {
			ni, _ := schedule.(*NearestIntervalWithErr)
			ni.SetError(true)
			Convey("should correctly set the Error value", func() {
				So(ni.Error(), ShouldBeTrue)
			})
			Convey("should correctly setup the ticker channel", func() {
				So(ni.C(), ShouldNotBeNil)
				assertSingleTickAfterDuration(schedule, TestNearestIntervalWithErrErrorInterval)
				// And then not again
				assertTickAfterDuration(schedule, TestNearestIntervalWithErrInterval*2, false)
			})
			Convey("and immediately stopping", func() {
				schedule.Stop()
				Convey("should halt the error rate ticking", func() {
					So(ni.C(), ShouldNotBeNil)
					assertTickAfterDuration(schedule, TestNearestIntervalWithErrInterval*2, false)
				})
			})
			Convey("and setting true again", func() {
				ni.SetError(true)
				Convey("should correctly reset the ticker channel to the error rate", func() {
					So(ni.C(), ShouldNotBeNil)
					assertSingleTickAfterDuration(schedule, TestNearestIntervalWithErrErrorInterval)
				})
			})
			Convey("and returning to non-error state", func() {
				ni.SetError(false)
				Convey("should correctly reset the ticker channel to the non-error rate", func() {
					So(ni.C(), ShouldNotBeNil)
					assertTicksAtSnapPoints(schedule, ni.interval, ni.offset, 3)
				})
			})
		})
		Convey("when setting the error to false", func() {
			ni, _ := schedule.(*NearestIntervalWithErr)
			ni.SetError(false)
			Convey("should correctly set the Error value", func() {
				So(ni.Error(), ShouldBeFalse)
			})
			Convey("should correctly reset the ticker channel to the non-error rate", func() {
				So(ni.C(), ShouldNotBeNil)
				assertTicksAtSnapPoints(schedule, ni.interval, ni.offset, 3)
			})
			Convey("and immediately stopping", func() {
				schedule.Stop()
				Convey("should halt the error rate ticking", func() {
					So(ni.C(), ShouldNotBeNil)
					assertTickAfterDuration(schedule, TestNearestIntervalWithErrInterval*2, false)
				})
			})
			Convey("and setting false again", func() {
				ni.SetError(false)
				Convey("should correctly reset the ticker channel to the non-error rate", func() {
					So(ni.C(), ShouldNotBeNil)
					assertTicksAtSnapPoints(schedule, ni.interval, ni.offset, 3)
				})
			})
		})
	})
	Convey("Given a NearestIntervalWithErr with an non-zero interval & zero error interval", t, func() {
		schedule := NewNearestIntervalWithErr(TestNearestIntervalWithErrInterval, 0)

		Convey("when setting the error to true", func() {
			ni, _ := schedule.(*NearestIntervalWithErr)
			ni.SetError(true)
			Convey("should correctly stop the ticker channel", func() {
				So(ni.C(), ShouldBeNil)
			})
		})
		Convey("when setting the error to false", func() {
			ni, _ := schedule.(*NearestIntervalWithErr)
			ni.SetError(false)
			Convey("should correctly reset the ticker channel to the non-error rate", func() {
				So(ni.C(), ShouldNotBeNil)
				assertTicksAtSnapPoints(schedule, ni.interval, ni.offset, 3)
			})
		})
	})
}
