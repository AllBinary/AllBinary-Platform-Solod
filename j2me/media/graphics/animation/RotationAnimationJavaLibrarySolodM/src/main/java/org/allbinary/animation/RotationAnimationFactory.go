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

// jclass RotationAnimationFactory extends Object implements AnimationInterfaceFactoryInterface ProceduralAnimationInterfaceFactoryInterface
// jfield RotationAnimationFactory totalAngle angleIncrement
var RotationAnimationFactory__sinit int64 = 0
func RotationAnimationFactory__clinit() int64 {
    if (RotationAnimationFactory__sinit != 0) {
        return 0
    }
    RotationAnimationFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func RotationAnimationFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func RotationAnimationFactory__s_createFactory_0() int64 {
    RotationAnimationFactory__clinit()
        var l_totalAngle int64 = jgetf_TOTAL_ANGLE(AngleFactory__s_getInstance_0())
        _ = l_totalAngle
        if (jexc != 0) {
    return 0
    }
        return RotationAnimationFactory__new_2(l_totalAngle, jr_i16((jidiv(l_totalAngle, jm_getGameControlFidelity_0(GameConfigurationCentral__s_getInstance_0())))))
    return 0
    return 0
}
func RotationAnimationFactory__init_2(this int64, p_totalAngle int64, p_angleIncrement int64) int64 {
    var l_totalAngle int64 = p_totalAngle
    _ = l_totalAngle
    var l_angleIncrement int64 = p_angleIncrement
    _ = l_angleIncrement
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    RotationAnimationFactory__initFields(this)
        RotationAnimationFactory__uset_totalAngle(this, l_totalAngle)
        RotationAnimationFactory__uset_angleIncrement(this, l_angleIncrement)
    return 0
    return 0
}
func RotationAnimationFactory__new_2(p_totalAngle int64, p_angleIncrement int64) int64 {
    RotationAnimationFactory__clinit()
    var this int64 = jnew(jcid_RotationAnimationFactory, jsize_RotationAnimationFactory)
    _ = this
    RotationAnimationFactory__init_2(this, p_totalAngle, p_angleIncrement)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RotationAnimationFactory__m_getInstance_1__pI(this int64, p_instanceId int64) int64 {
    var l_instanceId int64 = p_instanceId
    _ = l_instanceId
        return NullRotationAnimation__s_createTotalAngle_3__hUIU(AngleInfo__s_getInstance_1__hI(RotationAnimationFactory__uget_angleIncrement(this)), RotationAnimationFactory__uget_totalAngle(this), AnimationBehavior__s_getInstance_0())
    return 0
    return 0
}
func RotationAnimationFactory__m_getInstanceAnimation_1__pO(this int64, p_animationInterface int64) int64 {
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
        return NullRotationAnimation__s_createTotalAngle_3__hUIU(AngleInfo__s_getInstance_1__hI(RotationAnimationFactory__uget_angleIncrement(this)), RotationAnimationFactory__uget_totalAngle(this), AnimationBehavior__s_getInstance_0())
    return 0
    return 0
}
func RotationAnimationFactory__m_setInitialScale_1__pO(this int64, p_scaleProperties int64) int64 {
    var l_scaleProperties int64 = p_scaleProperties
    _ = l_scaleProperties
    return 0
    return 0
}

