// Generated Code Do Not Modify
// jpackage org.allbinary.time

// jclass StupidTimer extends Object
// jfield StupidTimer logUtil commonStrings nullUtil threadObjectUtil
var StupidTimer__sinit int64 = 0
func StupidTimer__clinit() int64 {
    if (StupidTimer__sinit != 0) {
        return 0
    }
    StupidTimer__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func StupidTimer__initFields(this int64) int64 {
    StupidTimer__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    StupidTimer__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    StupidTimer__uset_nullUtil(this, NullUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    StupidTimer__uset_threadObjectUtil(this, ThreadObjectUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func StupidTimer__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return StupidTimer__initFields(this)
    return 0
}
func StupidTimer__new_0() int64 {
    StupidTimer__clinit()
    var this int64 = jnew(jcid_StupidTimer, jsize_StupidTimer)
    _ = this
    StupidTimer__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func StupidTimer__m_visitBool_1__pO(this int64, p_visitorInterface int64) int64 {
    var l_visitorInterface int64 = p_visitorInterface
    _ = l_visitorInterface
        var l_result int64 = jm_visit_1__hU(l_visitorInterface, jgetf_NULL_OBJECT(StupidTimer__uget_nullUtil(this)))
        _ = l_result
        if (jexc != 0) {
    return 0
    }
        var l_result2 int64 = jm_booleanValue_0(l_result)
        _ = l_result2
        if (jexc != 0) {
    return 0
    }
        return l_result2
    return 0
    return 0
}
func StupidTimer__m_visit_2__pOO(this int64, p_visitorInterface int64, p_timeDelayHelper int64) int64 {
    var l_visitorInterface int64 = p_visitorInterface
    _ = l_visitorInterface
    var l_timeDelayHelper int64 = p_timeDelayHelper
    _ = l_timeDelayHelper
        var l_tookTooLong int64 = 0
        _ = l_tookTooLong
        var l_WAITING_FOR int64 = jr_literal(&jls_cd9326c8257f, "Waiting for: ")
        _ = l_WAITING_FOR
        PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), l_WAITING_FOR), jm_toString_1__hO__xVisitor(StringUtil__s_getInstance_0(), l_visitorInterface))), this, jgetf_VISIT(StupidTimer__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        var l_index int64 = 0
        _ = l_index
        for jt(jm_visitBool_1__hO__xVisitor(this, l_visitorInterface)) {
            if jt(jb(jirem(l_index, 10) == 0)) {
                PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), l_WAITING_FOR), l_index)), this, jgetf_VISIT(StupidTimer__uget_commonStrings(this)))
                if (jexc != 0) {
    break
    }
            }
            l_index = ji(l_index + 1)
            {
                jm_waitObjectFor_2__hOI(StupidTimer__uget_threadObjectUtil(this), this, 1800)
                if (jexc != 0) {
    break
    }
            }
            if jt(jm_isTimeTNT_0(l_timeDelayHelper)) {
                l_tookTooLong = 1
                break
            }
        }
        if (jexc != 0) {
    return 0
    }
        if jt(l_tookTooLong) {
            jm_put_4__hSOSO(StupidTimer__uget_logUtil(this), jgetf_EXCEPTION(StupidTimer__uget_commonStrings(this)), this, jgetf_VISIT(StupidTimer__uget_commonStrings(this)), Exception__new_1(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_ca56cde3c89f, "Took Too Long: ")), jm_toString_1__hO__xVisitor(StringUtil__s_getInstance_0(), l_visitorInterface)))))
            if (jexc != 0) {
    return 0
    }
        } else {
            PreLogUtil__s_put_3__hSOS(jm_toString_0(l_timeDelayHelper), this, jgetf_VISIT(StupidTimer__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func StupidTimer__m_stopWaiting_0(this int64) int64 {
        {
            jm_notifyObject_1__hO(StupidTimer__uget_threadObjectUtil(this), this)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
var jls_cd9326c8257f int64 = 0
var jls_ca56cde3c89f int64 = 0

