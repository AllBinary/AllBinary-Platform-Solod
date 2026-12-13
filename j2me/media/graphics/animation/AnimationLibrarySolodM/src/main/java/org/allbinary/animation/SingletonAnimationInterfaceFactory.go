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

// jclass SingletonAnimationInterfaceFactory extends Object implements AnimationInterfaceFactoryInterface ProceduralAnimationInterfaceFactoryInterface
// jfield SingletonAnimationInterfaceFactory animationInterface
var SingletonAnimationInterfaceFactory__sinit int64 = 0
func SingletonAnimationInterfaceFactory__clinit() int64 {
    if (SingletonAnimationInterfaceFactory__sinit != 0) {
        return 0
    }
    SingletonAnimationInterfaceFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func SingletonAnimationInterfaceFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func SingletonAnimationInterfaceFactory__init_1(this int64, p_animationInterface int64) int64 {
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SingletonAnimationInterfaceFactory__initFields(this)
        SingletonAnimationInterfaceFactory__uset_animationInterface(this, l_animationInterface)
    return 0
    return 0
}
func SingletonAnimationInterfaceFactory__new_1(p_animationInterface int64) int64 {
    SingletonAnimationInterfaceFactory__clinit()
    var this int64 = jnew(jcid_SingletonAnimationInterfaceFactory, jsize_SingletonAnimationInterfaceFactory)
    _ = this
    SingletonAnimationInterfaceFactory__init_1(this, p_animationInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SingletonAnimationInterfaceFactory__m_getInstance_1__pI(this int64, p_instanceId int64) int64 {
    var l_instanceId int64 = p_instanceId
    _ = l_instanceId
        return SingletonAnimationInterfaceFactory__uget_animationInterface(this)
    return 0
    return 0
}
func SingletonAnimationInterfaceFactory__m_getInstanceAnimation_1__pO(this int64, p_animationInterface int64) int64 {
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
        return SingletonAnimationInterfaceFactory__uget_animationInterface(this)
    return 0
    return 0
}
func SingletonAnimationInterfaceFactory__m_setInitialScale_1__pO(this int64, p_scaleProperties int64) int64 {
    var l_scaleProperties int64 = p_scaleProperties
    _ = l_scaleProperties
    return 0
    return 0
}

