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
// jpackage org.allbinary.game.layer

// jclass WaypointPathRunnableBase extends Object implements RunnableInterface PriorityRunnable
// jfield WaypointPathRunnableBase layerDistanceUtil pathFindingLayer targetPathFindingLayer priorityP runningP
var WaypointPathRunnableBase__sinit int64 = 0
func WaypointPathRunnableBase__clinit() int64 {
    if (WaypointPathRunnableBase__sinit != 0) {
        return 0
    }
    WaypointPathRunnableBase__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func WaypointPathRunnableBase__initFields(this int64) int64 {
    WaypointPathRunnableBase__uset_layerDistanceUtil(this, LayerDistanceUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    WaypointPathRunnableBase__uset_pathFindingLayer(this, NullPathFindingLayer__sget_NULL_PATH_FINDING_LAYER())
    if (jexc != 0) {
        return 0
    }
    WaypointPathRunnableBase__uset_targetPathFindingLayer(this, NullPathFindingLayer__sget_NULL_PATH_FINDING_LAYER())
    if (jexc != 0) {
        return 0
    }
    WaypointPathRunnableBase__uset_priorityP(this, Integer__sget_MAX_VALUE())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func WaypointPathRunnableBase__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return WaypointPathRunnableBase__initFields(this)
    return 0
}
func WaypointPathRunnableBase__new_0() int64 {
    WaypointPathRunnableBase__clinit()
    var this int64 = jnew(jcid_WaypointPathRunnableBase, jsize_WaypointPathRunnableBase)
    _ = this
    WaypointPathRunnableBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func WaypointPathRunnableBase__m_isRunning_0(this int64) int64 {
        return WaypointPathRunnableBase__uget_runningP(this)
    return 0
    return 0
}
func WaypointPathRunnableBase__m_setRunning_1__pZ(this int64, p_isRunning int64) int64 {
    var l_isRunning int64 = p_isRunning
    _ = l_isRunning
        WaypointPathRunnableBase__uset_runningP(this, l_isRunning)
    return 0
    return 0
}
func WaypointPathRunnableBase__m_setThread_1__pO(this int64, p_thread int64) int64 {
    var l_thread int64 = p_thread
    _ = l_thread
    return 0
    return 0
}
func WaypointPathRunnableBase__m_setTargetLayer_1__pO(this int64, p_waypointLayer int64) int64 {
    var l_waypointLayer int64 = p_waypointLayer
    _ = l_waypointLayer
        WaypointPathRunnableBase__uset_targetPathFindingLayer(this, l_waypointLayer)
        jm_setPriority_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func WaypointPathRunnableBase__m_setPriority_0(this int64) int64 {
        var l_pathFindingLayer int64 = WaypointPathRunnableBase__uget_pathFindingLayer(this)
        _ = l_pathFindingLayer
        var l_targetLayer int64 = WaypointPathRunnableBase__uget_targetPathFindingLayer(this)
        _ = l_targetLayer
        if jt(jb(l_targetLayer != 0)) {
            var l_distance int64 = jm_getDistance_2__hOO__xAllBinaryLayer_AllBinaryLayer(WaypointPathRunnableBase__uget_layerDistanceUtil(this), l_targetLayer, l_pathFindingLayer)
            _ = l_distance
            if (jexc != 0) {
    return 0
    }
            var l_distanceCategory int64 = jidiv(l_distance, 70)
            _ = l_distanceCategory
            WaypointPathRunnableBase__uset_priorityP(this, l_distanceCategory)
        }
    return 0
    return 0
}
func WaypointPathRunnableBase__m_getTargetLayer_0(this int64) int64 {
        return WaypointPathRunnableBase__uget_targetPathFindingLayer(this)
    return 0
    return 0
}
func WaypointPathRunnableBase__m_setUnitLayer_1__pO(this int64, p_unitLayer int64) int64 {
    var l_unitLayer int64 = p_unitLayer
    _ = l_unitLayer
        WaypointPathRunnableBase__uset_pathFindingLayer(this, l_unitLayer)
    return 0
    return 0
}
func WaypointPathRunnableBase__m_getPriority_0(this int64) int64 {
        return WaypointPathRunnableBase__uget_priorityP(this)
    return 0
    return 0
}
func WaypointPathRunnableBase__m_isDone_0(this int64) int64 {
        return 1
    return 0
    return 0
}
func WaypointPathRunnableBase__m_run_0(this int64) int64 {
    return 0
    return 0
}
func WaypointPathRunnableBase__m_reset_0(this int64) int64 {
    return 0
    return 0
}

