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
// jpackage org.allbinary.thread

// jclass ThreadUtil extends Object
// jfield ThreadUtil logUtil JOIN
var ThreadUtil__sinit int64 = 0
var ThreadUtil__sv_instance int64 = 0
func ThreadUtil__sget_instance() int64 {
    ThreadUtil__clinit()
    return ThreadUtil__sv_instance
    return 0
}
func ThreadUtil__sset_instance(v int64) int64 {
    ThreadUtil__clinit()
    ThreadUtil__sv_instance = v
    return v
    return 0
}
func ThreadUtil__clinit() int64 {
    if (ThreadUtil__sinit != 0) {
        return 0
    }
    ThreadUtil__sinit = 1
    Object__clinit()
    ThreadUtil__sv_instance = ThreadUtil__new_0()
    return 0
    return 0
}
func ThreadUtil__initFields(this int64) int64 {
    ThreadUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ThreadUtil__uset_JOIN(this, jr_literal(&jls_d95c3768bf59, "join"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ThreadUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ThreadUtil__initFields(this)
    return 0
}
func ThreadUtil__new_0() int64 {
    ThreadUtil__clinit()
    var this int64 = jnew(jcid_ThreadUtil, jsize_ThreadUtil)
    _ = this
    ThreadUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ThreadUtil__s_getInstance_0() int64 {
    ThreadUtil__clinit()
        return ThreadUtil__sget_instance()
    return 0
    return 0
}
func ThreadUtil__m_isRunning_1__pO(this int64, p_thread int64) int64 {
    var l_thread int64 = p_thread
    _ = l_thread
        if jt(jb(jt(jb(l_thread != 0)) && jt(jm_isAlive_0(l_thread)))) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
func ThreadUtil__m_join_1__pO(this int64, p_thread int64) int64 {
    var l_thread int64 = p_thread
    _ = l_thread
        if jt(jm_isRunning_1__hO__xThread(ThreadUtil__s_getInstance_0(), l_thread)) {
            jm_putF_3__hSOS(ThreadUtil__uget_logUtil(this), jr_literal(&jls_2169187fd3bd, "Waiting for Thread To Join/End"), this, ThreadUtil__uget_JOIN(this))
            if (jexc != 0) {
    return 0
    }
            jm_join_0(l_thread)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
var jls_d95c3768bf59 int64 = 0
var jls_2169187fd3bd int64 = 0

