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

// jclass CompoundRotationAnimationInterfaceFactory extends CompoundAnimationInterfaceFactory
var CompoundRotationAnimationInterfaceFactory__sinit int64 = 0
func CompoundRotationAnimationInterfaceFactory__clinit() int64 {
    if (CompoundRotationAnimationInterfaceFactory__sinit != 0) {
        return 0
    }
    CompoundRotationAnimationInterfaceFactory__sinit = 1
    CompoundAnimationInterfaceFactory__clinit()
    return 0
    return 0
}
func CompoundRotationAnimationInterfaceFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func CompoundRotationAnimationInterfaceFactory__init_2(this int64, p_basicAnimationInterfaceFactoryInterfaceArray int64, p_animationBehaviorFactory int64) int64 {
    var l_basicAnimationInterfaceFactoryInterfaceArray int64 = p_basicAnimationInterfaceFactoryInterfaceArray
    _ = l_basicAnimationInterfaceFactoryInterfaceArray
    var l_animationBehaviorFactory int64 = p_animationBehaviorFactory
    _ = l_animationBehaviorFactory
        CompoundAnimationInterfaceFactory__init_2(this, l_basicAnimationInterfaceFactoryInterfaceArray, l_animationBehaviorFactory)
        if (jexc != 0) {
    return 0
    }
        CompoundRotationAnimationInterfaceFactory__initFields(this)
        if jt(jb(l_animationBehaviorFactory == AnimationBehaviorFactory__s_getInstance_0())) {
            ForcedLogUtil__s_log_2__hSO(jr_literal(&jls_affa74b385b7, "Using default AnimationBehaviorFactory with IndexedAnimationFactory"), this)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CompoundRotationAnimationInterfaceFactory__new_2(p_basicAnimationInterfaceFactoryInterfaceArray int64, p_animationBehaviorFactory int64) int64 {
    CompoundRotationAnimationInterfaceFactory__clinit()
    var this int64 = jnew(jcid_CompoundRotationAnimationInterfaceFactory, jsize_CompoundRotationAnimationInterfaceFactory)
    _ = this
    CompoundRotationAnimationInterfaceFactory__init_2(this, p_basicAnimationInterfaceFactoryInterfaceArray, p_animationBehaviorFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CompoundRotationAnimationInterfaceFactory__m_createArray_1__pI(this int64, p_size int64) int64 {
    var l_size int64 = p_size
    _ = l_size
        return jr_newArray(l_size)
    return 0
    return 0
}
func CompoundRotationAnimationInterfaceFactory__m_createAnimation_1__pA(this int64, p_animationInterfaceArray int64) int64 {
    var l_animationInterfaceArray int64 = p_animationInterfaceArray
    _ = l_animationInterfaceArray
        return CompoundRotationAnimation__new_2(l_animationInterfaceArray, jm_getOrCreateInstance_0(CompoundRotationAnimationInterfaceFactory__uget_animationBehaviorFactory(this)))
    return 0
    return 0
}
var jls_affa74b385b7 int64 = 0

