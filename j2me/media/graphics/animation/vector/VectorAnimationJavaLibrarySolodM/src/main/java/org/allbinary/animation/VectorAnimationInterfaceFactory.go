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

// jclass VectorAnimationInterfaceFactory extends Object implements AnimationInterfaceFactoryInterface
// jfield VectorAnimationInterfaceFactory currentPoints basicColor animationBehaviorFactory
var VectorAnimationInterfaceFactory__sinit int64 = 0
func VectorAnimationInterfaceFactory__clinit() int64 {
    if (VectorAnimationInterfaceFactory__sinit != 0) {
        return 0
    }
    VectorAnimationInterfaceFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func VectorAnimationInterfaceFactory__initFields(this int64) int64 {
    VectorAnimationInterfaceFactory__uset_basicColor(this, jgetf_WHITE(BasicColorFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func VectorAnimationInterfaceFactory__init_3(this int64, p_currentPoints int64, p_basicColor int64, p_animationBehaviorFactory int64) int64 {
    var l_currentPoints int64 = p_currentPoints
    _ = l_currentPoints
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
    var l_animationBehaviorFactory int64 = p_animationBehaviorFactory
    _ = l_animationBehaviorFactory
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    VectorAnimationInterfaceFactory__initFields(this)
        VectorAnimationInterfaceFactory__uset_currentPoints(this, l_currentPoints)
        jm_setBasicColorP_1__hO__xBasicColor(this, l_basicColor)
        if (jexc != 0) {
    return 0
    }
        VectorAnimationInterfaceFactory__uset_animationBehaviorFactory(this, l_animationBehaviorFactory)
    return 0
    return 0
}
func VectorAnimationInterfaceFactory__new_3(p_currentPoints int64, p_basicColor int64, p_animationBehaviorFactory int64) int64 {
    VectorAnimationInterfaceFactory__clinit()
    var this int64 = jnew(jcid_VectorAnimationInterfaceFactory, jsize_VectorAnimationInterfaceFactory)
    _ = this
    VectorAnimationInterfaceFactory__init_3(this, p_currentPoints, p_basicColor, p_animationBehaviorFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func VectorAnimationInterfaceFactory__m_getInstance_1__pI(this int64, p_instanceId int64) int64 {
    var l_instanceId int64 = p_instanceId
    _ = l_instanceId
        return VectorAnimation__new_3(VectorAnimationInterfaceFactory__uget_currentPoints(this), jm_getBasicColorP_0(this), jm_getOrCreateInstance_0(VectorAnimationInterfaceFactory__uget_animationBehaviorFactory(this)))
    return 0
    return 0
}
func VectorAnimationInterfaceFactory__m_setBasicColorP_1__pO(this int64, p_basicColor int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        VectorAnimationInterfaceFactory__uset_basicColor(this, l_basicColor)
    return 0
    return 0
}
func VectorAnimationInterfaceFactory__m_getBasicColorP_0(this int64) int64 {
        return VectorAnimationInterfaceFactory__uget_basicColor(this)
    return 0
    return 0
}
func VectorAnimationInterfaceFactory__m_setInitialScale_1__pO(this int64, p_scaleProperties int64) int64 {
    var l_scaleProperties int64 = p_scaleProperties
    _ = l_scaleProperties
    return 0
    return 0
}

