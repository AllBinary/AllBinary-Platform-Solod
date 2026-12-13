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
// jpackage org.allbinary.animation

// jclass TimedVectorAnimation extends VectorAnimation
// jfield TimedVectorAnimation timeElapsedHelper
var TimedVectorAnimation__sinit int64 = 0
func TimedVectorAnimation__clinit() int64 {
    if (TimedVectorAnimation__sinit != 0) {
        return 0
    }
    TimedVectorAnimation__sinit = 1
    VectorAnimation__clinit()
    return 0
    return 0
}
func TimedVectorAnimation__initFields(this int64) int64 {
    TimedVectorAnimation__uset_timeElapsedHelper(this, TimeDelayHelper__new_1(200))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TimedVectorAnimation__init_3(this int64, p_currentPoints int64, p_basicColor int64, p_animationBehavior int64) int64 {
    var l_currentPoints int64 = p_currentPoints
    _ = l_currentPoints
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    var l_animationBehavior int64 = p_animationBehavior
    _ = l_animationBehavior
        VectorAnimation__init_3(this, l_currentPoints, l_basicColor, l_animationBehavior)
        if (jexc != 0) {
    return 0
    }
        TimedVectorAnimation__initFields(this)
    return 0
    return 0
}
func TimedVectorAnimation__new_3(p_currentPoints int64, p_basicColor int64, p_animationBehavior int64) int64 {
    TimedVectorAnimation__clinit()
    var this int64 = jnew(jcid_TimedVectorAnimation, jsize_TimedVectorAnimation)
    _ = this
    TimedVectorAnimation__init_3(this, p_currentPoints, p_basicColor, p_animationBehavior)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TimedVectorAnimation__m_nextFrame_0(this int64) int64 {
        if jt(jm_isTime_1__hL(TimedVectorAnimation__uget_timeElapsedHelper(this), jgetf_startTime(GameTickTimeDelayHelperFactory__s_getInstance_0()))) {
            VectorAnimation__m_nextFrame_0(this)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}

