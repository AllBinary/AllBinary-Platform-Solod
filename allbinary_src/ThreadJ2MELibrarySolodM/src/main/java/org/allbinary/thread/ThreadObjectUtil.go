// Generated Code Do Not Modify
// jpackage org.allbinary.thread

// jclass ThreadObjectUtil extends Object
// jfield ThreadObjectUtil NULL_PRIORITY_RUNNABLE
var ThreadObjectUtil__sinit int64 = 0
var ThreadObjectUtil__sv_instance int64 = 0
func ThreadObjectUtil__sget_instance() int64 {
    ThreadObjectUtil__clinit()
    return ThreadObjectUtil__sv_instance
    return 0
}
func ThreadObjectUtil__sset_instance(v int64) int64 {
    ThreadObjectUtil__clinit()
    ThreadObjectUtil__sv_instance = v
    return v
    return 0
}
func ThreadObjectUtil__clinit() int64 {
    if (ThreadObjectUtil__sinit != 0) {
        return 0
    }
    ThreadObjectUtil__sinit = 1
    Object__clinit()
    ThreadObjectUtil__sv_instance = ThreadObjectUtil__new_0()
    return 0
    return 0
}
func ThreadObjectUtil__initFields(this int64) int64 {
    ThreadObjectUtil__uset_NULL_PRIORITY_RUNNABLE(this, NullPriorityRunnable__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ThreadObjectUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ThreadObjectUtil__initFields(this)
    return 0
}
func ThreadObjectUtil__new_0() int64 {
    ThreadObjectUtil__clinit()
    var this int64 = jnew(jcid_ThreadObjectUtil, jsize_ThreadObjectUtil)
    _ = this
    ThreadObjectUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ThreadObjectUtil__s_getInstance_0() int64 {
    ThreadObjectUtil__clinit()
        return ThreadObjectUtil__sget_instance()
    return 0
    return 0
}
func ThreadObjectUtil__m_notifyObject_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        jm_notify_0(l_anyType)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ThreadObjectUtil__m_waitObject_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        jm_wait_0(l_anyType)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ThreadObjectUtil__m_waitObjectFor_2__pOL(this int64, p_anyType int64, p_delay int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_delay int64 = p_delay
    _ = l_delay
        jm_waitFor_2__hOL__xAny_long(TsUtil__s_getInstance_0(), l_anyType, l_delay)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ThreadObjectUtil__m_processThread_1__pO(this int64, p_runnable int64) int64 {
    var l_runnable int64 = p_runnable
    _ = l_runnable
        var l_thread int64 = Thread__new_1(l_runnable)
        _ = l_thread
        if (jexc != 0) {
    return 0
    }
        jm_start_0(l_thread)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

