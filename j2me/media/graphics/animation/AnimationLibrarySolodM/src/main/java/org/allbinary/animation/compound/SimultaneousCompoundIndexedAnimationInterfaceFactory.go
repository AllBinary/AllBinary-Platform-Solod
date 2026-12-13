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
// jpackage org.allbinary.animation.compound

// jclass SimultaneousCompoundIndexedAnimationInterfaceFactory extends CompoundAnimationInterfaceFactory
var SimultaneousCompoundIndexedAnimationInterfaceFactory__sinit int64 = 0
func SimultaneousCompoundIndexedAnimationInterfaceFactory__clinit() int64 {
    if (SimultaneousCompoundIndexedAnimationInterfaceFactory__sinit != 0) {
        return 0
    }
    SimultaneousCompoundIndexedAnimationInterfaceFactory__sinit = 1
    CompoundAnimationInterfaceFactory__clinit()
    return 0
    return 0
}
func SimultaneousCompoundIndexedAnimationInterfaceFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func SimultaneousCompoundIndexedAnimationInterfaceFactory__init_2(this int64, p_basicAnimationInterfaceFactoryInterfaceArray int64, p_animationBehaviorFactory int64) int64 {
    var l_basicAnimationInterfaceFactoryInterfaceArray int64 = p_basicAnimationInterfaceFactoryInterfaceArray
    _ = l_basicAnimationInterfaceFactoryInterfaceArray
    var l_animationBehaviorFactory int64 = p_animationBehaviorFactory
    _ = l_animationBehaviorFactory
        CompoundAnimationInterfaceFactory__init_2(this, l_basicAnimationInterfaceFactoryInterfaceArray, l_animationBehaviorFactory)
        if (jexc != 0) {
    return 0
    }
        SimultaneousCompoundIndexedAnimationInterfaceFactory__initFields(this)
    return 0
    return 0
}
func SimultaneousCompoundIndexedAnimationInterfaceFactory__new_2(p_basicAnimationInterfaceFactoryInterfaceArray int64, p_animationBehaviorFactory int64) int64 {
    SimultaneousCompoundIndexedAnimationInterfaceFactory__clinit()
    var this int64 = jnew(jcid_SimultaneousCompoundIndexedAnimationInterfaceFactory, jsize_SimultaneousCompoundIndexedAnimationInterfaceFactory)
    _ = this
    SimultaneousCompoundIndexedAnimationInterfaceFactory__init_2(this, p_basicAnimationInterfaceFactoryInterfaceArray, p_animationBehaviorFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SimultaneousCompoundIndexedAnimationInterfaceFactory__m_createArray_1__pI(this int64, p_size int64) int64 {
    var l_size int64 = p_size
    _ = l_size
        return jr_newArray(l_size)
    return 0
    return 0
}
func SimultaneousCompoundIndexedAnimationInterfaceFactory__m_createAnimation_1__pA(this int64, p_animationArray int64) int64 {
    var l_animationArray int64 = p_animationArray
    _ = l_animationArray
        return SimultaneousCompoundIndexedAnimation__new_2(l_animationArray, jm_getOrCreateInstance_0(SimultaneousCompoundIndexedAnimationInterfaceFactory__uget_animationBehaviorFactory(this)))
    return 0
    return 0
}

