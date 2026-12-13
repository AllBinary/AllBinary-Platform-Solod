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

// jclass NullSpecialAnimationFactory extends Object implements AnimationInterfaceFactoryInterface ProceduralAnimationInterfaceFactoryInterface
var NullSpecialAnimationFactory__sinit int64 = 0
var NullSpecialAnimationFactory__sv_NULL_SPECIAL_ANIMATION_FACTORY int64 = 0
func NullSpecialAnimationFactory__sget_NULL_SPECIAL_ANIMATION_FACTORY() int64 {
    NullSpecialAnimationFactory__clinit()
    return NullSpecialAnimationFactory__sv_NULL_SPECIAL_ANIMATION_FACTORY
    return 0
}
func NullSpecialAnimationFactory__sset_NULL_SPECIAL_ANIMATION_FACTORY(v int64) int64 {
    NullSpecialAnimationFactory__clinit()
    NullSpecialAnimationFactory__sv_NULL_SPECIAL_ANIMATION_FACTORY = v
    return v
    return 0
}
func NullSpecialAnimationFactory__clinit() int64 {
    if (NullSpecialAnimationFactory__sinit != 0) {
        return 0
    }
    NullSpecialAnimationFactory__sinit = 1
    Object__clinit()
    NullSpecialAnimationFactory__sv_NULL_SPECIAL_ANIMATION_FACTORY = NullSpecialAnimationFactory__new_0()
    return 0
    return 0
}
func NullSpecialAnimationFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func NullSpecialAnimationFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    NullSpecialAnimationFactory__initFields(this)
    return 0
    return 0
}
func NullSpecialAnimationFactory__new_0() int64 {
    NullSpecialAnimationFactory__clinit()
    var this int64 = jnew(jcid_NullSpecialAnimationFactory, jsize_NullSpecialAnimationFactory)
    _ = this
    NullSpecialAnimationFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullSpecialAnimationFactory__s_getFactoryInstance_0() int64 {
    NullSpecialAnimationFactory__clinit()
        return NullSpecialAnimationFactory__sget_NULL_SPECIAL_ANIMATION_FACTORY()
    return 0
    return 0
}
func NullSpecialAnimationFactory__m_getInstance_1__pI(this int64, p_instanceId int64) int64 {
    var l_instanceId int64 = p_instanceId
    _ = l_instanceId
        return SpecialAnimation__s_getInstance_0()
    return 0
    return 0
}
func NullSpecialAnimationFactory__m_getInstanceAnimation_1__pO(this int64, p_animationInterface int64) int64 {
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
        return SpecialAnimation__s_getInstance_0()
    return 0
    return 0
}
func NullSpecialAnimationFactory__m_setInitialScale_1__pO(this int64, p_scaleProperties int64) int64 {
    var l_scaleProperties int64 = p_scaleProperties
    _ = l_scaleProperties
    return 0
    return 0
}

