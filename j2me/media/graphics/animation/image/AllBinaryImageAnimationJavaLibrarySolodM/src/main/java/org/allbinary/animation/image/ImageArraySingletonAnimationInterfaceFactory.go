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

// jclass ImageArraySingletonAnimationInterfaceFactory extends SingletonAnimationInterfaceFactory
var ImageArraySingletonAnimationInterfaceFactory__sinit int64 = 0
func ImageArraySingletonAnimationInterfaceFactory__clinit() int64 {
    if (ImageArraySingletonAnimationInterfaceFactory__sinit != 0) {
        return 0
    }
    ImageArraySingletonAnimationInterfaceFactory__sinit = 1
    SingletonAnimationInterfaceFactory__clinit()
    return 0
    return 0
}
func ImageArraySingletonAnimationInterfaceFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func ImageArraySingletonAnimationInterfaceFactory__init_1(this int64, p_imageArray int64) int64 {
    var l_imageArray int64 = p_imageArray
    _ = l_imageArray
        SingletonAnimationInterfaceFactory__init_1(this, ImageArrayAnimation__new_2(l_imageArray, AnimationBehavior__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        ImageArraySingletonAnimationInterfaceFactory__initFields(this)
    return 0
    return 0
}
func ImageArraySingletonAnimationInterfaceFactory__new_1(p_imageArray int64) int64 {
    ImageArraySingletonAnimationInterfaceFactory__clinit()
    var this int64 = jnew(jcid_ImageArraySingletonAnimationInterfaceFactory, jsize_ImageArraySingletonAnimationInterfaceFactory)
    _ = this
    ImageArraySingletonAnimationInterfaceFactory__init_1(this, p_imageArray)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

