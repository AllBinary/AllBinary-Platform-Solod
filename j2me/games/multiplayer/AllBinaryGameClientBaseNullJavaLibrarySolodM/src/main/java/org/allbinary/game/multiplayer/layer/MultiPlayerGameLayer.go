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
// jpackage org.allbinary.game.multiplayer.layer

// jclass MultiPlayerGameLayer extends CollidableDestroyableDamageableLayer implements MultiPlayerGameLayerInterface
var MultiPlayerGameLayer__sinit int64 = 0
func MultiPlayerGameLayer__clinit() int64 {
    if (MultiPlayerGameLayer__sinit != 0) {
        return 0
    }
    MultiPlayerGameLayer__sinit = 1
    CollidableDestroyableDamageableLayer__clinit()
    return 0
    return 0
}
func MultiPlayerGameLayer__initFields(this int64) int64 {
    return 0
    return 0
}
func MultiPlayerGameLayer__init_5(this int64, p_remoteInfo int64, p_groupInterface int64, p_name int64, p_layerInfo int64, p_viewPosition int64) int64 {
    var l_remoteInfo int64 = p_remoteInfo
    _ = l_remoteInfo
    var l_groupInterface int64 = p_groupInterface
    _ = l_groupInterface
    var l_name int64 = p_name
    _ = l_name
    var l_layerInfo int64 = p_layerInfo
    _ = l_layerInfo
    var l_viewPosition int64 = p_viewPosition
    _ = l_viewPosition
        CollidableDestroyableDamageableLayer__init_4(this, l_groupInterface, l_name, l_layerInfo, l_viewPosition)
        if (jexc != 0) {
    return 0
    }
        MultiPlayerGameLayer__initFields(this)
    return 0
    return 0
}
func MultiPlayerGameLayer__new_5(p_remoteInfo int64, p_groupInterface int64, p_name int64, p_layerInfo int64, p_viewPosition int64) int64 {
    MultiPlayerGameLayer__clinit()
    var this int64 = jnew(jcid_MultiPlayerGameLayer, jsize_MultiPlayerGameLayer)
    _ = this
    MultiPlayerGameLayer__init_5(this, p_remoteInfo, p_groupInterface, p_name, p_layerInfo, p_viewPosition)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MultiPlayerGameLayer__m_getMultiplayerBehavior_0(this int64) int64 {
        return MultiplayerBehavior__sget_NULL_MULTIPLAYER_BEHAVIOR()
    return 0
    return 0
}
func MultiPlayerGameLayer__m_setPingInfo_1__pZ(this int64, p_show int64) int64 {
    var l_show int64 = p_show
    _ = l_show
    return 0
    return 0
}
func MultiPlayerGameLayer__m_setFiring_1__pI(this int64, p_firing int64) int64 {
    var l_firing int64 = p_firing
    _ = l_firing
    return 0
    return 0
}
func MultiPlayerGameLayer__m_getFiring_0(this int64) int64 {
        return 0
    return 0
    return 0
}

