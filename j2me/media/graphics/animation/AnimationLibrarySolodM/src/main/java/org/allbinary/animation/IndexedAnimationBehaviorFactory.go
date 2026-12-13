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
// jpackage org.allbinary.animation

// jclass IndexedAnimationBehaviorFactory extends AnimationBehaviorFactory
// jfield IndexedAnimationBehaviorFactory frameDelayTime loopTotal
var IndexedAnimationBehaviorFactory__sinit int64 = 0
func IndexedAnimationBehaviorFactory__clinit() int64 {
    if (IndexedAnimationBehaviorFactory__sinit != 0) {
        return 0
    }
    IndexedAnimationBehaviorFactory__sinit = 1
    AnimationBehaviorFactory__clinit()
    return 0
    return 0
}
func IndexedAnimationBehaviorFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func IndexedAnimationBehaviorFactory__init_2(this int64, p_loopTotal int64, p_frameDelayTime int64) int64 {
    var l_loopTotal int64 = p_loopTotal
    _ = l_loopTotal
    var l_frameDelayTime int64 = p_frameDelayTime
    _ = l_frameDelayTime
    AnimationBehaviorFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    IndexedAnimationBehaviorFactory__initFields(this)
        IndexedAnimationBehaviorFactory__uset_loopTotal(this, l_loopTotal)
        IndexedAnimationBehaviorFactory__uset_frameDelayTime(this, l_frameDelayTime)
    return 0
    return 0
}
func IndexedAnimationBehaviorFactory__new_2(p_loopTotal int64, p_frameDelayTime int64) int64 {
    IndexedAnimationBehaviorFactory__clinit()
    var this int64 = jnew(jcid_IndexedAnimationBehaviorFactory, jsize_IndexedAnimationBehaviorFactory)
    _ = this
    IndexedAnimationBehaviorFactory__init_2(this, p_loopTotal, p_frameDelayTime)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func IndexedAnimationBehaviorFactory__m_getOrCreateInstance_0(this int64) int64 {
        return IndexedAnimationBehavior__new_2(IndexedAnimationBehaviorFactory__uget_loopTotal(this), IndexedAnimationBehaviorFactory__uget_frameDelayTime(this))
    return 0
    return 0
}

