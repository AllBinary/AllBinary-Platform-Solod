//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//  
// Generated Code Do Not Modify
// jpackage org.allbinary.time

// jclass TimeUtil extends Object
var TimeUtil__sinit int64 = 0
var TimeUtil__sv_instance int64 = 0
func TimeUtil__sget_instance() int64 {
    TimeUtil__clinit()
    return TimeUtil__sv_instance
    return 0
}
func TimeUtil__sset_instance(v int64) int64 {
    TimeUtil__clinit()
    TimeUtil__sv_instance = v
    return v
    return 0
}
var TimeUtil__sv_calendar int64 = 0
func TimeUtil__sget_calendar() int64 {
    TimeUtil__clinit()
    return TimeUtil__sv_calendar
    return 0
}
func TimeUtil__sset_calendar(v int64) int64 {
    TimeUtil__clinit()
    TimeUtil__sv_calendar = v
    return v
    return 0
}
func TimeUtil__clinit() int64 {
    if (TimeUtil__sinit != 0) {
        return 0
    }
    TimeUtil__sinit = 1
    Object__clinit()
    TimeUtil__sv_instance = TimeUtil__new_0()
    TimeUtil__sv_calendar = Calendar__s_getInstance_0()
    return 0
    return 0
}
func TimeUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func TimeUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return TimeUtil__initFields(this)
    return 0
}
func TimeUtil__new_0() int64 {
    TimeUtil__clinit()
    var this int64 = jnew(jcid_TimeUtil, jsize_TimeUtil)
    _ = this
    TimeUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TimeUtil__s_getInstance_0() int64 {
    TimeUtil__clinit()
        return TimeUtil__sget_instance()
    return 0
    return 0
}
func TimeUtil__m_setCalendar_5__pOSSSS(this int64, p_calendar int64, p_yearString int64, p_monthString int64, p_dayString int64, p_hourString int64) int64 {
    var l_calendar int64 = p_calendar
    _ = l_calendar
    var l_yearString int64 = p_yearString
    _ = l_yearString
    var l_monthString int64 = p_monthString
    _ = l_monthString
    var l_dayString int64 = p_dayString
    _ = l_dayString
    var l_hourString int64 = p_hourString
    _ = l_hourString
        var l_year int64 = jm_intValue_0(Integer__new_1(l_yearString))
        _ = l_year
        if (jexc != 0) {
    return 0
    }
        var l_month int64 = jm_intValue_0(Integer__new_1(l_monthString))
        _ = l_month
        if (jexc != 0) {
    return 0
    }
        var l_day int64 = jm_intValue_0(Integer__new_1(l_dayString))
        _ = l_day
        if (jexc != 0) {
    return 0
    }
        var l_hour int64 = jm_intValue_0(Integer__new_1(l_hourString))
        _ = l_hour
        if (jexc != 0) {
    return 0
    }
        jm_set_5__hIIIII(l_calendar, l_year, l_month, l_day, l_hour, 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TimeUtil__m_setCalendarWithTime_7__pOSSSSSS(this int64, p_calendar int64, p_yearString int64, p_monthString int64, p_dayString int64, p_hourString int64, p_minuteString int64, p_secondString int64) int64 {
    var l_calendar int64 = p_calendar
    _ = l_calendar
    var l_yearString int64 = p_yearString
    _ = l_yearString
    var l_monthString int64 = p_monthString
    _ = l_monthString
    var l_dayString int64 = p_dayString
    _ = l_dayString
    var l_hourString int64 = p_hourString
    _ = l_hourString
    var l_minuteString int64 = p_minuteString
    _ = l_minuteString
    var l_secondString int64 = p_secondString
    _ = l_secondString
        var l_year int64 = jm_intValue_0(Integer__new_1(l_yearString))
        _ = l_year
        if (jexc != 0) {
    return 0
    }
        var l_month int64 = jm_intValue_0(Integer__new_1(l_monthString))
        _ = l_month
        if (jexc != 0) {
    return 0
    }
        var l_day int64 = jm_intValue_0(Integer__new_1(l_dayString))
        _ = l_day
        if (jexc != 0) {
    return 0
    }
        var l_hour int64 = jm_intValue_0(Integer__new_1(l_hourString))
        _ = l_hour
        if (jexc != 0) {
    return 0
    }
        var l_minute int64 = jm_intValue_0(Integer__new_1(l_minuteString))
        _ = l_minute
        if (jexc != 0) {
    return 0
    }
        var l_second int64 = jm_intValue_0(Integer__new_1(l_secondString))
        _ = l_second
        if (jexc != 0) {
    return 0
    }
        jm_set_6__hIIIIII(l_calendar, l_year, l_month, l_day, l_hour, l_minute, l_second)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TimeUtil__m_setExpirationCalendar_7__pOSSSSSS(this int64, p_calendar int64, p_yearsString int64, p_monthsString int64, p_daysString int64, p_hoursString int64, p_minutesString int64, p_secondsString int64) int64 {
    var l_calendar int64 = p_calendar
    _ = l_calendar
    var l_yearsString int64 = p_yearsString
    _ = l_yearsString
    var l_monthsString int64 = p_monthsString
    _ = l_monthsString
    var l_daysString int64 = p_daysString
    _ = l_daysString
    var l_hoursString int64 = p_hoursString
    _ = l_hoursString
    var l_minutesString int64 = p_minutesString
    _ = l_minutesString
    var l_secondsString int64 = p_secondsString
    _ = l_secondsString
        var l_year int64 = ji(jm_get_1__hI(l_calendar, Calendar__sget_YEAR()) + jm_intValue_0(Integer__new_1(l_yearsString)))
        _ = l_year
        if (jexc != 0) {
    return 0
    }
        var l_month int64 = ji(jm_get_1__hI(l_calendar, Calendar__sget_MONTH()) + jm_intValue_0(Integer__new_1(l_monthsString)))
        _ = l_month
        if (jexc != 0) {
    return 0
    }
        var l_day int64 = ji(jm_get_1__hI(l_calendar, Calendar__sget_DAY_OF_MONTH()) + jm_intValue_0(Integer__new_1(l_daysString)))
        _ = l_day
        if (jexc != 0) {
    return 0
    }
        var l_hour int64 = ji(jm_get_1__hI(l_calendar, Calendar__sget_HOUR()) + jm_intValue_0(Integer__new_1(l_hoursString)))
        _ = l_hour
        if (jexc != 0) {
    return 0
    }
        var l_minute int64 = ji(jm_get_1__hI(l_calendar, Calendar__sget_MINUTE()) + jm_intValue_0(Integer__new_1(l_minutesString)))
        _ = l_minute
        if (jexc != 0) {
    return 0
    }
        var l_second int64 = ji(jm_get_1__hI(l_calendar, Calendar__sget_SECOND()) + jm_intValue_0(Integer__new_1(l_secondsString)))
        _ = l_second
        if (jexc != 0) {
    return 0
    }
        jm_set_6__hIIIIII(l_calendar, l_year, l_month, l_day, l_hour, l_minute, l_second)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func TimeUtil__m_getTotalTime_6__pSSSSSS(this int64, p_yearString int64, p_monthString int64, p_dayString int64, p_hourString int64, p_minuteString int64, p_secondString int64) int64 {
    var l_yearString int64 = p_yearString
    _ = l_yearString
    var l_monthString int64 = p_monthString
    _ = l_monthString
    var l_dayString int64 = p_dayString
    _ = l_dayString
    var l_hourString int64 = p_hourString
    _ = l_hourString
    var l_minuteString int64 = p_minuteString
    _ = l_minuteString
    var l_secondString int64 = p_secondString
    _ = l_secondString
        var l_time int64 = jm_getTimeInMillis_0(TimeUtil__sget_calendar())
        _ = l_time
        if (jexc != 0) {
    return 0
    }
        jm_setExpirationCalendar_7__hOSSSSSS(this, TimeUtil__sget_calendar(), l_yearString, l_monthString, l_dayString, l_hourString, l_minuteString, l_secondString)
        if (jexc != 0) {
    return 0
    }
        var l_timeDelta int64 = jm_getTimeInMillis_0(TimeUtil__sget_calendar())
        _ = l_timeDelta
        if (jexc != 0) {
    return 0
    }
        return jlsub(l_timeDelta, l_time)
    return 0
    return 0
}

