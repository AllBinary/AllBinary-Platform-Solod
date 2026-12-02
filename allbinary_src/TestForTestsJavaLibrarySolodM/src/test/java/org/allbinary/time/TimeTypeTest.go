// Generated Code Do Not Modify
// jpackage org.allbinary.time
// jclass TimeTypeTest extends Object
var TimeTypeTest__sinit int64 = 0
func TimeTypeTest__clinit() int64 {
	if (TimeTypeTest__sinit != 0) {
		return 0
	}
	TimeTypeTest__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func TimeTypeTest__initFields(this int64) int64 {
	return 0
	return 0
}
func TimeTypeTest__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return TimeTypeTest__initFields(this)
	return 0
}
func TimeTypeTest__new_0() int64 {
	TimeTypeTest__clinit()
	var this int64 = jnew(jcid_TimeTypeTest, jsize_TimeTypeTest)
	_ = this
	TimeTypeTest__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TimeTypeTest__s_millisForHourLocal_1__pI(p_hour int64) int64 {
	TimeTypeTest__clinit()
	var l_hour int64 = p_hour
	_ = l_hour
	var l_cal int64 = Calendar__s_getInstance_0()
	_ = l_cal
	if (jexc != 0) {
		return 0
	}
	jm_set_2__hII(l_cal, Calendar__sget_HOUR_OF_DAY(), l_hour)
	if (jexc != 0) {
		return 0
	}
	jm_set_2__hII(l_cal, Calendar__sget_MINUTE(), 0)
	if (jexc != 0) {
		return 0
	}
	jm_set_2__hII(l_cal, Calendar__sget_SECOND(), 0)
	if (jexc != 0) {
		return 0
	}
	jm_set_2__hII(l_cal, Calendar__sget_MILLISECOND(), 0)
	if (jexc != 0) {
		return 0
	}
	return jm_getTimeInMillis_0(l_cal)
	return 0
	return 0
}
func TimeTypeTest__m_isNight_returnsTrue_for_hours_less_than_6_0(this int64) int64 {
	{
		var jiterable_N67060 int64 = jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(6), 0, 0), 1, 1), 2, 2), 3, 3), 4, 4), 5, 5)
		_ = jiterable_N67060
		var jiterator_N67060 int64 = jm_iterator_0(jiterable_N67060)
		_ = jiterator_N67060
		for ((jexc == 0) && (jm_hasNext_0(jiterator_N67060) != 0)) {
			var l_h int64 = jm_next_0(jiterator_N67060)
			_ = l_h
			var l_util int64 = TestableTimeTypeUtil__new_1(l_h)
			_ = l_util
			if (jexc != 0) {
				break
			}
			Assertions__s_assertTrue_2__hZS(jm_isNight_0(l_util), jr_concat(jr_literal(&jls_8ff321bbc7b1, "Expected night for hour="), jr_strOfLong(l_h)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeTypeTest__m_isNight_returnsTrue_for_hours_greater_than_18_0(this int64) int64 {
	{
		var jiterable_N67282 int64 = jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(5), 0, 19), 1, 20), 2, 21), 3, 22), 4, 23)
		_ = jiterable_N67282
		var jiterator_N67282 int64 = jm_iterator_0(jiterable_N67282)
		_ = jiterator_N67282
		for ((jexc == 0) && (jm_hasNext_0(jiterator_N67282) != 0)) {
			var l_h int64 = jm_next_0(jiterator_N67282)
			_ = l_h
			var l_util int64 = TestableTimeTypeUtil__new_1(l_h)
			_ = l_util
			if (jexc != 0) {
				break
			}
			Assertions__s_assertTrue_2__hZS(jm_isNight_0(l_util), jr_concat(jr_literal(&jls_8ff321bbc7b1, "Expected night for hour="), jr_strOfLong(l_h)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeTypeTest__m_isNight_returnsFalse_for_boundary_hours_6_and_18_0(this int64) int64 {
	{
		var jiterable_N67500 int64 = jr_aput(jr_aput(jr_newArray(2), 0, 6), 1, 18)
		_ = jiterable_N67500
		var jiterator_N67500 int64 = jm_iterator_0(jiterable_N67500)
		_ = jiterator_N67500
		for ((jexc == 0) && (jm_hasNext_0(jiterator_N67500) != 0)) {
			var l_h int64 = jm_next_0(jiterator_N67500)
			_ = l_h
			var l_util int64 = TestableTimeTypeUtil__new_1(l_h)
			_ = l_util
			if (jexc != 0) {
				break
			}
			Assertions__s_assertFalse_2__hZS(jm_isNight_0(l_util), jr_concat(jr_literal(&jls_5fbef7b69c3d, "Expected day for boundary hour="), jr_strOfLong(l_h)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeTypeTest__m_getNightOrDay_returns_expected_label_0(this int64) int64 {
	var l_nightUtil int64 = TestableTimeTypeUtil__new_1(0)
	_ = l_nightUtil
	if (jexc != 0) {
		return 0
	}
	Assertions__s_assertEquals_2__hSS(jgetf_NIGHT(l_nightUtil), jm_getNightOrDay_0(l_nightUtil))
	if (jexc != 0) {
		return 0
	}
	var l_dayUtil int64 = TestableTimeTypeUtil__new_1(12)
	_ = l_dayUtil
	if (jexc != 0) {
		return 0
	}
	Assertions__s_assertEquals_2__hSS(jgetf_DAY(l_dayUtil), jm_getNightOrDay_0(l_dayUtil))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeTypeTest__m_getHourOfDay_long_converts_epoch_to_local_hour_0(this int64) int64 {
	var l_util int64 = TimeTypeUtil__new_0()
	_ = l_util
	if (jexc != 0) {
		return 0
	}
	{
		var jiterable_N67988 int64 = jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(5), 0, 0), 1, 6), 2, 12), 3, 18), 4, 23)
		_ = jiterable_N67988
		var jiterator_N67988 int64 = jm_iterator_0(jiterable_N67988)
		_ = jiterator_N67988
		for ((jexc == 0) && (jm_hasNext_0(jiterator_N67988) != 0)) {
			var l_h int64 = jm_next_0(jiterator_N67988)
			_ = l_h
			var l_millis int64 = TimeTypeTest__s_millisForHourLocal_1__hI(l_h)
			_ = l_millis
			if (jexc != 0) {
				break
			}
			Assertions__s_assertEquals_3__hIUS(l_h, jm_getHourOfDay_1__hL(l_util, l_millis), jr_concat(jr_literal(&jls_c322a971b166, "Hour mismatch for h="), jr_strOfLong(l_h)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeTypeTest__m_isNight_long_expected_ranges_0(this int64) int64 {
	var l_util int64 = TimeTypeUtil__new_0()
	_ = l_util
	if (jexc != 0) {
		return 0
	}
	{
		var jiterable_N68264 int64 = jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(11), 0, 0), 1, 1), 2, 2), 3, 3), 4, 4), 5, 5), 6, 19), 7, 20), 8, 21), 9, 22), 10, 23)
		_ = jiterable_N68264
		var jiterator_N68264 int64 = jm_iterator_0(jiterable_N68264)
		_ = jiterator_N68264
		for ((jexc == 0) && (jm_hasNext_0(jiterator_N68264) != 0)) {
			var l_h int64 = jm_next_0(jiterator_N68264)
			_ = l_h
			var l_millis int64 = TimeTypeTest__s_millisForHourLocal_1__hI(l_h)
			_ = l_millis
			if (jexc != 0) {
				break
			}
			Assertions__s_assertTrue_2__hZS(jm_isNight_1__hL(l_util, l_millis), jr_concat(jr_literal(&jls_8ff321bbc7b1, "Expected night for hour="), jr_strOfLong(l_h)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	{
		var jiterable_N68480 int64 = jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(4), 0, 6), 1, 7), 2, 12), 3, 18)
		_ = jiterable_N68480
		var jiterator_N68480 int64 = jm_iterator_0(jiterable_N68480)
		_ = jiterator_N68480
		for ((jexc == 0) && (jm_hasNext_0(jiterator_N68480) != 0)) {
			var l_h int64 = jm_next_0(jiterator_N68480)
			_ = l_h
			var l_millis int64 = TimeTypeTest__s_millisForHourLocal_1__hI(l_h)
			_ = l_millis
			if (jexc != 0) {
				break
			}
			Assertions__s_assertFalse_2__hZS(jm_isNight_1__hL(l_util, l_millis), jr_concat(jr_literal(&jls_5dd650518685, "Expected day for hour="), jr_strOfLong(l_h)))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeTypeTest__m_getNightOrDay_long_consistency_0(this int64) int64 {
	var l_util int64 = TimeTypeUtil__new_0()
	_ = l_util
	if (jexc != 0) {
		return 0
	}
	var l_nightMillis int64 = TimeTypeTest__s_millisForHourLocal_1__hI(0)
	_ = l_nightMillis
	if (jexc != 0) {
		return 0
	}
	var l_dayMillis int64 = TimeTypeTest__s_millisForHourLocal_1__hI(12)
	_ = l_dayMillis
	if (jexc != 0) {
		return 0
	}
	Assertions__s_assertEquals_2__hSS(jgetf_NIGHT(l_util), jm_getNightOrDay_1__hL(l_util, l_nightMillis))
	if (jexc != 0) {
		return 0
	}
	Assertions__s_assertEquals_2__hSS(jgetf_DAY(l_util), jm_getNightOrDay_1__hL(l_util, l_dayMillis))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeTypeTest__m_boundaries_day_for_long_based_api_0(this int64) int64 {
	var l_util int64 = TimeTypeUtil__new_0()
	_ = l_util
	if (jexc != 0) {
		return 0
	}
	{
		var jiterable_N69052 int64 = jr_aput(jr_aput(jr_newArray(2), 0, 6), 1, 18)
		_ = jiterable_N69052
		var jiterator_N69052 int64 = jm_iterator_0(jiterable_N69052)
		_ = jiterator_N69052
		for ((jexc == 0) && (jm_hasNext_0(jiterator_N69052) != 0)) {
			var l_h int64 = jm_next_0(jiterator_N69052)
			_ = l_h
			var l_millis int64 = TimeTypeTest__s_millisForHourLocal_1__hI(l_h)
			_ = l_millis
			if (jexc != 0) {
				break
			}
			Assertions__s_assertFalse_1__hZ(jm_isNight_1__hL(l_util, l_millis))
			if (jexc != 0) {
				break
			}
			Assertions__s_assertEquals_2__hSS(jgetf_DAY(l_util), jm_getNightOrDay_1__hL(l_util, l_millis))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeTypeTest__m_constants_accessible_and_stable_0(this int64) int64 {
	var l_util int64 = TimeTypeUtil__new_0()
	_ = l_util
	if (jexc != 0) {
		return 0
	}
	Assertions__s_assertEquals_2__hSS(jr_literal(&jls_c60859be07b5, "Night"), jgetf_NIGHT(l_util))
	if (jexc != 0) {
		return 0
	}
	Assertions__s_assertEquals_2__hSS(jr_literal(&jls_c58d31ee788d, "Day"), jgetf_DAY(l_util))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeTypeTest__m_getInstance_returns_same_singleton_0(this int64) int64 {
	var l_a int64 = TimeTypeUtil__s_getInstance_0()
	_ = l_a
	if (jexc != 0) {
		return 0
	}
	var l_b int64 = TimeTypeUtil__s_getInstance_0()
	_ = l_b
	if (jexc != 0) {
		return 0
	}
	Assertions__s_assertSame_2__hOO(l_a, l_b)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
// jclass TestableTimeTypeUtil extends Object
// jfield TestableTimeTypeUtil hour
// jouter TestableTimeTypeUtil TimeTypeTest
var TestableTimeTypeUtil__sinit int64 = 0
func TestableTimeTypeUtil__clinit() int64 {
	if (TestableTimeTypeUtil__sinit != 0) {
		return 0
	}
	TestableTimeTypeUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func TestableTimeTypeUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func TimeTypeTest__init_1(this int64, p_hour int64) int64 {
	var l_hour int64 = p_hour
	_ = l_hour
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	TimeTypeTest__initFields(this)
	TimeTypeTest__uset_hour(this, l_hour)
	return 0
	return 0
}
func TimeTypeTest__new_1(p_hour int64) int64 {
	TimeTypeTest__clinit()
	var this int64 = jnew(jcid_TimeTypeTest, jsize_TimeTypeTest)
	_ = this
	TimeTypeTest__init_1(this, p_hour)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TimeTypeTest__m_getHourOfDay_0(this int64) int64 {
	return TimeTypeTest__uget_hour(this)
	return 0
	return 0
}
var jls_8ff321bbc7b1 int64 = 0
var jls_5fbef7b69c3d int64 = 0
var jls_c322a971b166 int64 = 0
var jls_5dd650518685 int64 = 0
var jls_c60859be07b5 int64 = 0
var jls_c58d31ee788d int64 = 0

