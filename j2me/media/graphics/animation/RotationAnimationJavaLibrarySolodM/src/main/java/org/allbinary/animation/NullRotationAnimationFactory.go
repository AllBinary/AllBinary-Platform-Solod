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

// jclass NullRotationAnimationFactory extends Object implements AnimationInterfaceFactoryInterface ProceduralAnimationInterfaceFactoryInterface
// jfield NullRotationAnimationFactory NULL_ROTATION_ANIMATION_ARRAY NULL_ANIMATION
var NullRotationAnimationFactory__sinit int64 = 0
var NullRotationAnimationFactory__sv_NULL_ROTATION_ANIMATION_FACTORY int64 = 0
func NullRotationAnimationFactory__sget_NULL_ROTATION_ANIMATION_FACTORY() int64 {
    NullRotationAnimationFactory__clinit()
    return NullRotationAnimationFactory__sv_NULL_ROTATION_ANIMATION_FACTORY
    return 0
}
func NullRotationAnimationFactory__sset_NULL_ROTATION_ANIMATION_FACTORY(v int64) int64 {
    NullRotationAnimationFactory__clinit()
    NullRotationAnimationFactory__sv_NULL_ROTATION_ANIMATION_FACTORY = v
    return v
    return 0
}
func NullRotationAnimationFactory__clinit() int64 {
    if (NullRotationAnimationFactory__sinit != 0) {
        return 0
    }
    NullRotationAnimationFactory__sinit = 1
    Object__clinit()
    NullRotationAnimationFactory__sv_NULL_ROTATION_ANIMATION_FACTORY = NullRotationAnimationFactory__new_0()
    return 0
    return 0
}
func NullRotationAnimationFactory__initFields(this int64) int64 {
    NullRotationAnimationFactory__uset_NULL_ROTATION_ANIMATION_ARRAY(this, jr_newArray(0))
    if (jexc != 0) {
        return 0
    }
    NullRotationAnimationFactory__uset_NULL_ANIMATION(this, NullRotationAnimation2__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func NullRotationAnimationFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    NullRotationAnimationFactory__initFields(this)
    return 0
    return 0
}
func NullRotationAnimationFactory__new_0() int64 {
    NullRotationAnimationFactory__clinit()
    var this int64 = jnew(jcid_NullRotationAnimationFactory, jsize_NullRotationAnimationFactory)
    _ = this
    NullRotationAnimationFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullRotationAnimationFactory__s_getFactoryInstance_0() int64 {
    NullRotationAnimationFactory__clinit()
        return NullRotationAnimationFactory__sget_NULL_ROTATION_ANIMATION_FACTORY()
    return 0
    return 0
}
func NullRotationAnimationFactory__m_getInstance_1__pI(this int64, p_instanceId int64) int64 {
    var l_instanceId int64 = p_instanceId
    _ = l_instanceId
        return NullRotationAnimationFactory__uget_NULL_ANIMATION(this)
    return 0
    return 0
}
func NullRotationAnimationFactory__m_getInstanceAnimation_1__pO(this int64, p_animationInterface int64) int64 {
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
        return NullRotationAnimationFactory__uget_NULL_ANIMATION(this)
    return 0
    return 0
}
func NullRotationAnimationFactory__m_setInitialScale_1__pO(this int64, p_scaleProperties int64) int64 {
    var l_scaleProperties int64 = p_scaleProperties
    _ = l_scaleProperties
    return 0
    return 0
}

