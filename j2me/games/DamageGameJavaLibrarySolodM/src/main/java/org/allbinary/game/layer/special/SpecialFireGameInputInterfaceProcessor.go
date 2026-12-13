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
// jpackage org.allbinary.game.layer.special

// jclass SpecialFireGameInputInterfaceProcessor extends SpecialGameInputInterfaceProcessor
var SpecialFireGameInputInterfaceProcessor__sinit int64 = 0
func SpecialFireGameInputInterfaceProcessor__clinit() int64 {
    if (SpecialFireGameInputInterfaceProcessor__sinit != 0) {
        return 0
    }
    SpecialFireGameInputInterfaceProcessor__sinit = 1
    SpecialGameInputInterfaceProcessor__clinit()
    return 0
    return 0
}
func SpecialFireGameInputInterfaceProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func SpecialFireGameInputInterfaceProcessor__init_1(this int64, p_collidableDestroyableDamageableLayer int64) int64 {
    var l_collidableDestroyableDamageableLayer int64 = p_collidableDestroyableDamageableLayer
    _ = l_collidableDestroyableDamageableLayer
        SpecialGameInputInterfaceProcessor__init_1(this, l_collidableDestroyableDamageableLayer)
        if (jexc != 0) {
    return 0
    }
        SpecialFireGameInputInterfaceProcessor__initFields(this)
    return 0
    return 0
}
func SpecialFireGameInputInterfaceProcessor__new_1(p_collidableDestroyableDamageableLayer int64) int64 {
    SpecialFireGameInputInterfaceProcessor__clinit()
    var this int64 = jnew(jcid_SpecialFireGameInputInterfaceProcessor, jsize_SpecialFireGameInputInterfaceProcessor)
    _ = this
    SpecialFireGameInputInterfaceProcessor__init_1(this, p_collidableDestroyableDamageableLayer)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SpecialFireGameInputInterfaceProcessor__m_processEvent_2__pOO(this int64, p_allbinaryLayerManager int64, p_gameKeyEvent int64) int64 {
    var l_allbinaryLayerManager int64 = p_allbinaryLayerManager
    _ = l_allbinaryLayerManager
    var l_gameKeyEvent int64 = p_gameKeyEvent
    _ = l_gameKeyEvent
        jm_fire_2__hOO__xAllBinaryLayerManager_GameKeyEvent(SpecialFireGameInputInterfaceProcessor__uget_specialGameInputInterface(this), l_allbinaryLayerManager, l_gameKeyEvent)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

