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

// jclass ImageArrayAnimationFactory extends Object implements AnimationInterfaceFactoryInterface
// jfield ImageArrayAnimationFactory dx dy imageArray animationBehaviorFactory
var ImageArrayAnimationFactory__sinit int64 = 0
func ImageArrayAnimationFactory__clinit() int64 {
    if (ImageArrayAnimationFactory__sinit != 0) {
        return 0
    }
    ImageArrayAnimationFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func ImageArrayAnimationFactory__initFields(this int64) int64 {
    ImageArrayAnimationFactory__uset_dx(this, 0)
    if (jexc != 0) {
        return 0
    }
    ImageArrayAnimationFactory__uset_dy(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ImageArrayAnimationFactory__init_4(this int64, p_imageArray int64, p_dx int64, p_dy int64, p_animationBehaviorFactory int64) int64 {
    var l_imageArray int64 = p_imageArray
    _ = l_imageArray
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
    var l_animationBehaviorFactory int64 = p_animationBehaviorFactory
    _ = l_animationBehaviorFactory
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ImageArrayAnimationFactory__initFields(this)
        ImageArrayAnimationFactory__uset_imageArray(this, l_imageArray)
        ImageArrayAnimationFactory__uset_animationBehaviorFactory(this, l_animationBehaviorFactory)
        ImageArrayAnimationFactory__uset_dx(this, l_dx)
        ImageArrayAnimationFactory__uset_dy(this, l_dy)
    return 0
    return 0
}
func ImageArrayAnimationFactory__new_4(p_imageArray int64, p_dx int64, p_dy int64, p_animationBehaviorFactory int64) int64 {
    ImageArrayAnimationFactory__clinit()
    var this int64 = jnew(jcid_ImageArrayAnimationFactory, jsize_ImageArrayAnimationFactory)
    _ = this
    ImageArrayAnimationFactory__init_4(this, p_imageArray, p_dx, p_dy, p_animationBehaviorFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageArrayAnimationFactory__m_getInstance_1__pI(this int64, p_instanceId int64) int64 {
    var l_instanceId int64 = p_instanceId
    _ = l_instanceId
        if jt(jb(jt(jb(ImageArrayAnimationFactory__uget_dx(this) != 0)) || jt(jb(ImageArrayAnimationFactory__uget_dy(this) != 0)))) {
            return AdjustedImageArrayAnimation__new_4(ImageArrayAnimationFactory__uget_imageArray(this), ImageArrayAnimationFactory__uget_dx(this), ImageArrayAnimationFactory__uget_dy(this), jm_getOrCreateInstance_0(ImageArrayAnimationFactory__uget_animationBehaviorFactory(this)))
        } else {
            return ImageArrayAnimation__new_2(ImageArrayAnimationFactory__uget_imageArray(this), AnimationBehavior__s_getInstance_0())
        }
    return 0
    return 0
}
func ImageArrayAnimationFactory__m_setInitialScale_1__pO(this int64, p_scaleProperties int64) int64 {
    var l_scaleProperties int64 = p_scaleProperties
    _ = l_scaleProperties
    return 0
    return 0
}

