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

// jclass PathFindingThreadPool extends ThreadPool
var PathFindingThreadPool__sinit int64 = 0
var PathFindingThreadPool__sv_instance int64 = 0
func PathFindingThreadPool__sget_instance() int64 {
    PathFindingThreadPool__clinit()
    return PathFindingThreadPool__sv_instance
    return 0
}
func PathFindingThreadPool__sset_instance(v int64) int64 {
    PathFindingThreadPool__clinit()
    PathFindingThreadPool__sv_instance = v
    return v
    return 0
}
func PathFindingThreadPool__clinit() int64 {
    if (PathFindingThreadPool__sinit != 0) {
        return 0
    }
    PathFindingThreadPool__sinit = 1
    ThreadPool__clinit()
    PathFindingThreadPool__sv_instance = PathFindingThreadPool__new_3(jr_literal(&jls_87220e3f0533, "PathFinding"), 1, 1)
    return 0
    return 0
}
func PathFindingThreadPool__initFields(this int64) int64 {
    return 0
    return 0
}
func PathFindingThreadPool__s_getInstance_0() int64 {
    PathFindingThreadPool__clinit()
        return PathFindingThreadPool__sget_instance()
    return 0
    return 0
}
func PathFindingThreadPool__init_3(this int64, p_poolName int64, p_numThreads int64, p_priority int64) int64 {
    var l_poolName int64 = p_poolName
    _ = l_poolName
    var l_numThreads int64 = p_numThreads
    _ = l_numThreads
    var l_priority int64 = p_priority
    _ = l_priority
        ThreadPool__init_3(this, l_poolName, l_numThreads, ThreadPool__sget_NORMAL_PRIORITY())
        if (jexc != 0) {
    return 0
    }
        PathFindingThreadPool__initFields(this)
    return 0
    return 0
}
func PathFindingThreadPool__new_3(p_poolName int64, p_numThreads int64, p_priority int64) int64 {
    PathFindingThreadPool__clinit()
    var this int64 = jnew(jcid_PathFindingThreadPool, jsize_PathFindingThreadPool)
    _ = this
    PathFindingThreadPool__init_3(this, p_poolName, p_numThreads, p_priority)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PathFindingThreadPool__m_runTaskWithPriority_1__pO(this int64, p_task int64) int64 {
    var l_task int64 = p_task
    _ = l_task
        ThreadPool__m_runTaskWithPriority_1__hO__xPriorityRunnable(this, l_task)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PathFindingThreadPool__m_runTask_1__pO(this int64, p_task int64) int64 {
    var l_task int64 = p_task
    _ = l_task
        ThreadPool__m_runTask_1__hO__xRunnable(this, l_task)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PathFindingThreadPool__m_startTask_1__pO(this int64, p_task int64) int64 {
    var l_task int64 = p_task
    _ = l_task
    return 0
    return 0
}
func PathFindingThreadPool__m_completedTask_1__pO(this int64, p_task int64) int64 {
    var l_task int64 = p_task
    _ = l_task
    return 0
    return 0
}
var jls_87220e3f0533 int64 = 0

