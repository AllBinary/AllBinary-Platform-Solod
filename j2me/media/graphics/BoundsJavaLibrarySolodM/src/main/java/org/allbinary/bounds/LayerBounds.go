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
// jpackage org.allbinary.bounds

// jclass LayerBounds extends Object implements BoundsChangeEventListener
// jfield LayerBounds logUtil rectangle
var LayerBounds__sinit int64 = 0
func LayerBounds__clinit() int64 {
    if (LayerBounds__sinit != 0) {
        return 0
    }
    LayerBounds__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func LayerBounds__initFields(this int64) int64 {
    LayerBounds__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LayerBounds__init_1(this int64, p_rectangle int64) int64 {
    var l_rectangle int64 = p_rectangle
    _ = l_rectangle
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LayerBounds__initFields(this)
        LayerBounds__uset_rectangle(this, l_rectangle)
    return 0
    return 0
}
func LayerBounds__new_1(p_rectangle int64) int64 {
    LayerBounds__clinit()
    var this int64 = jnew(jcid_LayerBounds, jsize_LayerBounds)
    _ = this
    LayerBounds__init_1(this, p_rectangle)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LayerBounds__m_getRectangleP_0(this int64) int64 {
        return LayerBounds__uget_rectangle(this)
    return 0
    return 0
}
func LayerBounds__m_visit_1__pO(this int64, p_boundsVisitorInterface int64) int64 {
    var l_boundsVisitorInterface int64 = p_boundsVisitorInterface
    _ = l_boundsVisitorInterface
    return 0
    return 0
}
func LayerBounds__m_onEvent_1__pO(this int64, p_eventObject int64) int64 {
    var l_eventObject int64 = p_eventObject
    _ = l_eventObject
        ForcedLogUtil__s_log_2__hSO(jgetf_PERFORMANCE_MESSAGE(EventStrings__s_getInstance_0()), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LayerBounds__m_onBoundsChangeEvent_1__pO(this int64, p_boundsChangeEvent int64) int64 {
    var l_boundsChangeEvent int64 = p_boundsChangeEvent
    _ = l_boundsChangeEvent
        LayerBounds__uset_rectangle(this, jm_getRectangle_0(l_boundsChangeEvent))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

