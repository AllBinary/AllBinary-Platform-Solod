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

// jclass TimedVectorAnimationFactory extends Object implements VectorAnimationFactoryInterface
var TimedVectorAnimationFactory__sinit int64 = 0
func TimedVectorAnimationFactory__clinit() int64 {
    if (TimedVectorAnimationFactory__sinit != 0) {
        return 0
    }
    TimedVectorAnimationFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func TimedVectorAnimationFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func TimedVectorAnimationFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return TimedVectorAnimationFactory__initFields(this)
    return 0
}
func TimedVectorAnimationFactory__new_0() int64 {
    TimedVectorAnimationFactory__clinit()
    var this int64 = jnew(jcid_TimedVectorAnimationFactory, jsize_TimedVectorAnimationFactory)
    _ = this
    TimedVectorAnimationFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TimedVectorAnimationFactory__m_getInstance_2__pAO(this int64, p_points int64, p_basicColor int64) int64 {
    var l_points int64 = p_points
    _ = l_points
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        return TimedVectorAnimation__new_3(l_points, l_basicColor, AnimationBehavior__s_getInstance_0())
    return 0
    return 0
}

