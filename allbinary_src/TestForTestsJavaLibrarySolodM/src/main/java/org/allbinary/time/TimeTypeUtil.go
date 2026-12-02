// Generated Code Do Not Modify
// jpackage org.allbinary.time
// jclass TimeTypeUtil extends Object
// jfield TimeTypeUtil NIGHT DAY
var TimeTypeUtil__sinit int64 = 0
var TimeTypeUtil__sv_instance int64 = 0
func TimeTypeUtil__sget_instance() int64 {
	TimeTypeUtil__clinit()
	return TimeTypeUtil__sv_instance
	return 0
}
func TimeTypeUtil__sset_instance(v int64) int64 {
	TimeTypeUtil__clinit()
	TimeTypeUtil__sv_instance = v
	return v
	return 0
}
func TimeTypeUtil__clinit() int64 {
	if (TimeTypeUtil__sinit != 0) {
		return 0
	}
	TimeTypeUtil__sinit = 1
	Object__clinit()
	TimeTypeUtil__sv_instance = TimeTypeUtil__new_0()
	return 0
	return 0
}
func TimeTypeUtil__initFields(this int64) int64 {
	TimeTypeUtil__uset_NIGHT(this, jr_literal(&jls_c60859be07b5, "Night"))
	if (jexc != 0) {
		return 0
	}
	TimeTypeUtil__uset_DAY(this, jr_literal(&jls_c58d31ee788d, "Day"))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func TimeTypeUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return TimeTypeUtil__initFields(this)
	return 0
}
func TimeTypeUtil__new_0() int64 {
	TimeTypeUtil__clinit()
	var this int64 = jnew(jcid_TimeTypeUtil, jsize_TimeTypeUtil)
	_ = this
	TimeTypeUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func TimeTypeUtil__s_getInstance_0() int64 {
	TimeTypeUtil__clinit()
	return TimeTypeUtil__sget_instance()
	return 0
	return 0
}
func TimeTypeUtil__m_isNight_0(this int64) int64 {
	var l_hoursOfDay int64 = jm_getHourOfDay_0(this)
	_ = l_hoursOfDay
	if (jexc != 0) {
		return 0
	}
	return jb((jt(jb((l_hoursOfDay < 6))) || jt(jb((l_hoursOfDay > 18)))))
	return 0
	return 0
}
func TimeTypeUtil__m_getHourOfDay_0(this int64) int64 {
	var l_calendar int64 = Calendar__s_getInstance_0()
	_ = l_calendar
	if (jexc != 0) {
		return 0
	}
	return jm_get_1__hI(l_calendar, Calendar__sget_HOUR_OF_DAY())
	return 0
	return 0
}
func TimeTypeUtil__m_getNightOrDay_0(this int64) int64 {
	var jif1 int64 = 0
	if jt(jm_isNight_0(this)) {
		jif1 = TimeTypeUtil__uget_NIGHT(this)
	} else {
		jif1 = TimeTypeUtil__uget_DAY(this)
	}
	return jif1
	return 0
	return 0
}
func TimeTypeUtil__m_getHourOfDay_1__pL(this int64, p_timeInMillis int64) int64 {
	var l_timeInMillis int64 = p_timeInMillis
	_ = l_timeInMillis
	var l_calendar int64 = Calendar__s_getInstance_0()
	_ = l_calendar
	if (jexc != 0) {
		return 0
	}
	jm_setTimeInMillis_1__hL(l_calendar, l_timeInMillis)
	if (jexc != 0) {
		return 0
	}
	return jm_get_1__hI(l_calendar, Calendar__sget_HOUR_OF_DAY())
	return 0
	return 0
}
func TimeTypeUtil__m_isNight_1__pL(this int64, p_timeInMillis int64) int64 {
	var l_timeInMillis int64 = p_timeInMillis
	_ = l_timeInMillis
	var l_hoursOfDay int64 = jm_getHourOfDay_1__hL(this, l_timeInMillis)
	_ = l_hoursOfDay
	if (jexc != 0) {
		return 0
	}
	return jb((jt(jb((l_hoursOfDay < 6))) || jt(jb((l_hoursOfDay > 18)))))
	return 0
	return 0
}
func TimeTypeUtil__m_getNightOrDay_1__pL(this int64, p_timeInMillis int64) int64 {
	var l_timeInMillis int64 = p_timeInMillis
	_ = l_timeInMillis
	var jif1 int64 = 0
	if jt(jm_isNight_1__hL(this, l_timeInMillis)) {
		jif1 = TimeTypeUtil__uget_NIGHT(this)
	} else {
		jif1 = TimeTypeUtil__uget_DAY(this)
	}
	return jif1
	return 0
	return 0
}
var jls_c60859be07b5 int64 = 0
var jls_c58d31ee788d int64 = 0

