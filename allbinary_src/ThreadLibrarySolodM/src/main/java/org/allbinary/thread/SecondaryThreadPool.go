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

// jclass SecondaryThreadPool extends ThreadPool
var SecondaryThreadPool__sinit int64 = 0
var SecondaryThreadPool__sv_instance int64 = 0
func SecondaryThreadPool__sget_instance() int64 {
    SecondaryThreadPool__clinit()
    return SecondaryThreadPool__sv_instance
    return 0
}
func SecondaryThreadPool__sset_instance(v int64) int64 {
    SecondaryThreadPool__clinit()
    SecondaryThreadPool__sv_instance = v
    return v
    return 0
}
func SecondaryThreadPool__clinit() int64 {
    if (SecondaryThreadPool__sinit != 0) {
        return 0
    }
    SecondaryThreadPool__sinit = 1
    ThreadPool__clinit()
    SecondaryThreadPool__sv_instance = SecondaryThreadPool__new_3(jr_literal(&jls_9d6dd028c1d3, "Secondary"), 1, ThreadPool__sget_NORMAL_PRIORITY())
    return 0
    return 0
}
func SecondaryThreadPool__initFields(this int64) int64 {
    return 0
    return 0
}
func SecondaryThreadPool__s_getInstance_0() int64 {
    SecondaryThreadPool__clinit()
        return SecondaryThreadPool__sget_instance()
    return 0
    return 0
}
func SecondaryThreadPool__init_3(this int64, p_poolName int64, p_numThreads int64, p_priority int64) int64 {
    var l_poolName int64 = p_poolName
    _ = l_poolName
    var l_numThreads int64 = p_numThreads
    _ = l_numThreads
    var l_priority int64 = p_priority
    _ = l_priority
        ThreadPool__init_3(this, l_poolName, l_numThreads, l_priority)
        if (jexc != 0) {
    return 0
    }
        SecondaryThreadPool__initFields(this)
    return 0
    return 0
}
func SecondaryThreadPool__new_3(p_poolName int64, p_numThreads int64, p_priority int64) int64 {
    SecondaryThreadPool__clinit()
    var this int64 = jnew(jcid_SecondaryThreadPool, jsize_SecondaryThreadPool)
    _ = this
    SecondaryThreadPool__init_3(this, p_poolName, p_numThreads, p_priority)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SecondaryThreadPool__m_runTask_1__pO(this int64, p_task int64) int64 {
    var l_task int64 = p_task
    _ = l_task
        jm_putF_3__hSOS(SecondaryThreadPool__uget_logUtil(this), jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(StringMaker__new_0(), jm_toString_1__hO__xRunnable(StringUtil__s_getInstance_0(), l_task)), System__s_currentTimeMillis_0())), this, jgetf_ADD_TASK(SecondaryThreadPool__uget_threadPoolStrings(this)))
        if (jexc != 0) {
    return 0
    }
        ThreadPool__m_runTask_1__hO__xRunnable(this, l_task)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SecondaryThreadPool__m_startTask_1__pO(this int64, p_task int64) int64 {
    var l_task int64 = p_task
    _ = l_task
        jm_putF_3__hSOS(SecondaryThreadPool__uget_logUtil(this), jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_START_TASK(SecondaryThreadPool__uget_threadPoolStrings(this))), jm_toString_1__hO__xRunnable(StringUtil__s_getInstance_0(), l_task)), System__s_currentTimeMillis_0())), this, jgetf_RUN(SecondaryThreadPool__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SecondaryThreadPool__m_completedTask_1__pO(this int64, p_task int64) int64 {
    var l_task int64 = p_task
    _ = l_task
        jm_putF_3__hSOS(SecondaryThreadPool__uget_logUtil(this), jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_COMPLETE_TASK(SecondaryThreadPool__uget_threadPoolStrings(this))), jm_toString_1__hO__xRunnable(StringUtil__s_getInstance_0(), l_task)), System__s_currentTimeMillis_0())), this, jgetf_RUN(SecondaryThreadPool__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_9d6dd028c1d3 int64 = 0

