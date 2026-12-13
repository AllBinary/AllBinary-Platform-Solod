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
// jpackage org.allbinary.game.layer.weapon

// jclass SimpleWeaponLayer extends WeaponLayer
var SimpleWeaponLayer__sinit int64 = 0
func SimpleWeaponLayer__clinit() int64 {
    if (SimpleWeaponLayer__sinit != 0) {
        return 0
    }
    SimpleWeaponLayer__sinit = 1
    WeaponLayer__clinit()
    return 0
    return 0
}
func SimpleWeaponLayer__initFields(this int64) int64 {
    return 0
    return 0
}
func SimpleWeaponLayer__s_createDestroyed_0() int64 {
    SimpleWeaponLayer__clinit()
        return jm_getInstanceAnimation_1__hU(jm_getProcedural_1__hS(FeaturedAnimationInterfaceFactoryInterfaceFactory__s_getInstance_0(), jgetf_THIRD_EXPLOSION_RESOURCE(ExplosionResources__s_getInstance_0())), jm_getInstance_1__hI(NullIndexedAnimationFactory__s_getFactoryInstance_0(), 0))
    return 0
    return 0
}
func SimpleWeaponLayer__init_8(this int64, p_name int64, p_remoteInfo int64, p_multiPlayerType int64, p_movement int64, p_animationInterface int64, p_destroyedAnimationInterface int64, p_rectangle int64, p_viewPosition int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_remoteInfo int64 = p_remoteInfo
    _ = l_remoteInfo
    var l_multiPlayerType int64 = p_multiPlayerType
    _ = l_multiPlayerType
    var l_movement int64 = p_movement
    _ = l_movement
    var l_animationInterface int64 = p_animationInterface
    _ = l_animationInterface
    var l_destroyedAnimationInterface int64 = p_destroyedAnimationInterface
    _ = l_destroyedAnimationInterface
    var l_rectangle int64 = p_rectangle
    _ = l_rectangle
    var l_viewPosition int64 = p_viewPosition
    _ = l_viewPosition
        WeaponLayer__init_8(this, l_name, l_remoteInfo, l_multiPlayerType, l_movement, l_animationInterface, l_destroyedAnimationInterface, l_rectangle, l_viewPosition)
        if (jexc != 0) {
    return 0
    }
        SimpleWeaponLayer__initFields(this)
        jm_setCollidableInferface_1__hO__xCollidableWeaponBehavior(this, CollidableWeaponBehavior__new_1(1))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func SimpleWeaponLayer__new_8(p_name int64, p_remoteInfo int64, p_multiPlayerType int64, p_movement int64, p_animationInterface int64, p_destroyedAnimationInterface int64, p_rectangle int64, p_viewPosition int64) int64 {
    SimpleWeaponLayer__clinit()
    var this int64 = jnew(jcid_SimpleWeaponLayer, jsize_SimpleWeaponLayer)
    _ = this
    SimpleWeaponLayer__init_8(this, p_name, p_remoteInfo, p_multiPlayerType, p_movement, p_animationInterface, p_destroyedAnimationInterface, p_rectangle, p_viewPosition)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

