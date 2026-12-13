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
// jpackage org.allbinary.animation.image

// jclass PooledImageArrayRotationAnimationFactory extends Object implements AnimationInterfaceFactoryInterface
// jfield PooledImageArrayRotationAnimationFactory allBinaryImageRotationAnimationInfo animationBehaviorFactory
var PooledImageArrayRotationAnimationFactory__sinit int64 = 0
func PooledImageArrayRotationAnimationFactory__clinit() int64 {
    if (PooledImageArrayRotationAnimationFactory__sinit != 0) {
        return 0
    }
    PooledImageArrayRotationAnimationFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func PooledImageArrayRotationAnimationFactory__initFields(this int64) int64 {
    PooledImageArrayRotationAnimationFactory__uset_allBinaryImageRotationAnimationInfo(this, jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PooledImageArrayRotationAnimationFactory__s_createFactory_2__pOO(p_image int64, p_animationBehaviorFactory int64) int64 {
    PooledImageArrayRotationAnimationFactory__clinit()
    var l_image int64 = p_image
    _ = l_image
    var l_animationBehaviorFactory int64 = p_animationBehaviorFactory
    _ = l_animationBehaviorFactory
        var l_totalAngle int64 = jgetf_TOTAL_ANGLE(AngleFactory__s_getInstance_0())
        _ = l_totalAngle
        if (jexc != 0) {
    return 0
    }
        var l_angleIncrement int64 = (jidiv(l_totalAngle, jm_getGameControlFidelity_0(GameConfigurationCentral__s_getInstance_0())))
        _ = l_angleIncrement
        if (jexc != 0) {
    return 0
    }
        return PooledImageArrayRotationAnimationFactory__new_7(l_image, jm_getWidth_0(l_image), jm_getHeight_0(l_image), ji(0 - (jishr(jm_getWidth_0(l_image), 2))), ji(0 - (jishr(jm_getHeight_0(l_image), 2))), l_angleIncrement, l_animationBehaviorFactory)
    return 0
    return 0
}
func PooledImageArrayRotationAnimationFactory__s_createDXY_4__pOIIO(p_image int64, p_dx int64, p_dy int64, p_animationBehaviorFactory int64) int64 {
    PooledImageArrayRotationAnimationFactory__clinit()
    var l_image int64 = p_image
    _ = l_image
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
    var l_animationBehaviorFactory int64 = p_animationBehaviorFactory
    _ = l_animationBehaviorFactory
        var l_totalAngle int64 = jgetf_TOTAL_ANGLE(AngleFactory__s_getInstance_0())
        _ = l_totalAngle
        if (jexc != 0) {
    return 0
    }
        var l_angleIncrement int64 = (jidiv(l_totalAngle, jm_getGameControlFidelity_0(GameConfigurationCentral__s_getInstance_0())))
        _ = l_angleIncrement
        if (jexc != 0) {
    return 0
    }
        return PooledImageArrayRotationAnimationFactory__new_7(l_image, jm_getWidth_0(l_image), jm_getHeight_0(l_image), l_dx, l_dy, l_angleIncrement, l_animationBehaviorFactory)
    return 0
    return 0
}
func PooledImageArrayRotationAnimationFactory__init_7(this int64, p_image int64, p_width int64, p_height int64, p_dx int64, p_dy int64, p_angleIncrement int64, p_animationBehaviorFactory int64) int64 {
    var l_image int64 = p_image
    _ = l_image
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
    var l_angleIncrement int64 = p_angleIncrement
    _ = l_angleIncrement
    var l_animationBehaviorFactory int64 = p_animationBehaviorFactory
    _ = l_animationBehaviorFactory
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PooledImageArrayRotationAnimationFactory__initFields(this)
        PooledImageArrayRotationAnimationFactory__uset_animationBehaviorFactory(this, l_animationBehaviorFactory)
        var l_totalAngle int64 = jgetf_TOTAL_ANGLE(AngleFactory__s_getInstance_0())
        _ = l_totalAngle
        if (jexc != 0) {
    return 0
    }
        var l_imageArray int64 = jm_generate_3__hOII__xImage_int_int(ImageToRotationImageArrayUtil__s_getInstance_0(), l_image, l_angleIncrement, l_totalAngle)
        _ = l_imageArray
        if (jexc != 0) {
    return 0
    }
        PooledImageArrayRotationAnimationFactory__uset_allBinaryImageRotationAnimationInfo(this, ImageArrayRotationAnimationInfo__new_5(l_imageArray, l_angleIncrement, l_totalAngle, l_dx, l_dy))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PooledImageArrayRotationAnimationFactory__new_7(p_image int64, p_width int64, p_height int64, p_dx int64, p_dy int64, p_angleIncrement int64, p_animationBehaviorFactory int64) int64 {
    PooledImageArrayRotationAnimationFactory__clinit()
    var this int64 = jnew(jcid_PooledImageArrayRotationAnimationFactory, jsize_PooledImageArrayRotationAnimationFactory)
    _ = this
    PooledImageArrayRotationAnimationFactory__init_7(this, p_image, p_width, p_height, p_dx, p_dy, p_angleIncrement, p_animationBehaviorFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PooledImageArrayRotationAnimationFactory__m_getInstance_1__pI(this int64, p_instanceId int64) int64 {
    var l_instanceId int64 = p_instanceId
    _ = l_instanceId
        return AdjustedImageArrayRotationAnimation__s_createAdjustedImageArrayRotationAnimationInfo_2__hOU(PooledImageArrayRotationAnimationFactory__uget_allBinaryImageRotationAnimationInfo(this), jm_getOrCreateInstance_0(PooledImageArrayRotationAnimationFactory__uget_animationBehaviorFactory(this)))
    return 0
    return 0
}
func PooledImageArrayRotationAnimationFactory__m_setInitialScale_1__pO(this int64, p_scaleProperties int64) int64 {
    var l_scaleProperties int64 = p_scaleProperties
    _ = l_scaleProperties
    return 0
    return 0
}

