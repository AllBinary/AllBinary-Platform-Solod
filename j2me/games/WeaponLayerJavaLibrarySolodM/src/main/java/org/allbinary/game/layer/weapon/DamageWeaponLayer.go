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

// jclass DamageWeaponLayer extends WeaponLayer
var DamageWeaponLayer__sinit int64 = 0
func DamageWeaponLayer__clinit() int64 {
    if (DamageWeaponLayer__sinit != 0) {
        return 0
    }
    DamageWeaponLayer__sinit = 1
    WeaponLayer__clinit()
    return 0
    return 0
}
func DamageWeaponLayer__initFields(this int64) int64 {
    return 0
    return 0
}
func DamageWeaponLayer__init_11(this int64, p_name int64, p_remoteInfo int64, p_movement int64, p_animationInterface int64, p_destroyedAnimationInterface int64, p_rectangle int64, p_viewPosition int64, p_username int64, p_actorSessionId int64, p_id int64, p_multiPlayerType int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_remoteInfo int64 = p_remoteInfo
    _ = l_remoteInfo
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
    var l_username int64 = p_username
    _ = l_username
    var l_actorSessionId int64 = p_actorSessionId
    _ = l_actorSessionId
    var l_id int64 = p_id
    _ = l_id
    var l_multiPlayerType int64 = p_multiPlayerType
    _ = l_multiPlayerType
        WeaponLayer__init_8(this, l_name, l_remoteInfo, l_multiPlayerType, l_movement, l_animationInterface, l_destroyedAnimationInterface, l_rectangle, l_viewPosition)
        if (jexc != 0) {
    return 0
    }
        DamageWeaponLayer__initFields(this)
        jm_setCollidableInferface_1__hO__xCollidableDamageWeaponBehavior(this, CollidableDamageWeaponBehavior__new_1(1))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DamageWeaponLayer__new_11(p_name int64, p_remoteInfo int64, p_movement int64, p_animationInterface int64, p_destroyedAnimationInterface int64, p_rectangle int64, p_viewPosition int64, p_username int64, p_actorSessionId int64, p_id int64, p_multiPlayerType int64) int64 {
    DamageWeaponLayer__clinit()
    var this int64 = jnew(jcid_DamageWeaponLayer, jsize_DamageWeaponLayer)
    _ = this
    DamageWeaponLayer__init_11(this, p_name, p_remoteInfo, p_movement, p_animationInterface, p_destroyedAnimationInterface, p_rectangle, p_viewPosition, p_username, p_actorSessionId, p_id, p_multiPlayerType)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}

