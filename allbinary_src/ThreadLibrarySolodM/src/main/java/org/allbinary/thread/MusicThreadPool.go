// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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

// jclass MusicThreadPool extends ThreadPool
var MusicThreadPool__sinit int64 = 0
var MusicThreadPool__sv_THREAD_POOL int64 = 0
func MusicThreadPool__sget_THREAD_POOL() int64 {
    MusicThreadPool__clinit()
    return MusicThreadPool__sv_THREAD_POOL
    return 0
}
func MusicThreadPool__sset_THREAD_POOL(v int64) int64 {
    MusicThreadPool__clinit()
    MusicThreadPool__sv_THREAD_POOL = v
    return v
    return 0
}
func MusicThreadPool__clinit() int64 {
    if (MusicThreadPool__sinit != 0) {
        return 0
    }
    MusicThreadPool__sinit = 1
    ThreadPool__clinit()
    MusicThreadPool__sv_THREAD_POOL = ThreadPool__new_3(jr_literal(&jls_5b7fd1ce3301, "Music"), 2, ThreadPool__sget_NORMAL_PRIORITY())
    return 0
    return 0
}
func MusicThreadPool__initFields(this int64) int64 {
    return 0
    return 0
}
func MusicThreadPool__s_getInstance_0() int64 {
    MusicThreadPool__clinit()
        return MusicThreadPool__sget_THREAD_POOL()
    return 0
    return 0
}
func MusicThreadPool__init_3(this int64, p_poolName int64, p_numThreads int64, p_priority int64) int64 {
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
        MusicThreadPool__initFields(this)
    return 0
    return 0
}
func MusicThreadPool__new_3(p_poolName int64, p_numThreads int64, p_priority int64) int64 {
    MusicThreadPool__clinit()
    var this int64 = jnew(jcid_MusicThreadPool, jsize_MusicThreadPool)
    _ = this
    MusicThreadPool__init_3(this, p_poolName, p_numThreads, p_priority)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MusicThreadPool__m_runTask_1__pO(this int64, p_task int64) int64 {
    var l_task int64 = p_task
    _ = l_task
        jm_putF_3__hSOS(MusicThreadPool__uget_logUtil(this), jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(StringMaker__new_0(), jm_toString_1__hO__xRunnable(StringUtil__s_getInstance_0(), l_task)), System__s_currentTimeMillis_0())), this, jgetf_ADD_TASK(MusicThreadPool__uget_threadPoolStrings(this)))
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
func MusicThreadPool__m_startTask_1__pO(this int64, p_task int64) int64 {
    var l_task int64 = p_task
    _ = l_task
        jm_putF_3__hSOS(MusicThreadPool__uget_logUtil(this), jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_START_TASK(MusicThreadPool__uget_threadPoolStrings(this))), jm_toString_1__hO__xRunnable(StringUtil__s_getInstance_0(), l_task)), System__s_currentTimeMillis_0())), this, jgetf_RUN(MusicThreadPool__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func MusicThreadPool__m_completedTask_1__pO(this int64, p_task int64) int64 {
    var l_task int64 = p_task
    _ = l_task
        jm_putF_3__hSOS(MusicThreadPool__uget_logUtil(this), jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_COMPLETE_TASK(MusicThreadPool__uget_threadPoolStrings(this))), jm_toString_1__hO__xRunnable(StringUtil__s_getInstance_0(), l_task)), System__s_currentTimeMillis_0())), this, jgetf_RUN(MusicThreadPool__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_5b7fd1ce3301 int64 = 0

