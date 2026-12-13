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

// jclass SpecialStrafeLeftGameInputInterfaceProcessor extends SpecialGameInputInterfaceProcessor
var SpecialStrafeLeftGameInputInterfaceProcessor__sinit int64 = 0
func SpecialStrafeLeftGameInputInterfaceProcessor__clinit() int64 {
    if (SpecialStrafeLeftGameInputInterfaceProcessor__sinit != 0) {
        return 0
    }
    SpecialStrafeLeftGameInputInterfaceProcessor__sinit = 1
    SpecialGameInputInterfaceProcessor__clinit()
    return 0
    return 0
}
func SpecialStrafeLeftGameInputInterfaceProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func SpecialStrafeLeftGameInputInterfaceProcessor__init_1(this int64, p_collidableDestroyableDamageableLayer int64) int64 {
    var l_collidableDestroyableDamageableLayer int64 = p_collidableDestroyableDamageableLayer
    _ = l_collidableDestroyableDamageableLayer
        SpecialGameInputInterfaceProcessor__init_1(this, l_collidableDestroyableDamageableLayer)
        if (jexc != 0) {
    return 0
    }
        SpecialStrafeLeftGameInputInterfaceProcessor__initFields(this)
    return 0
    return 0
}
func SpecialStrafeLeftGameInputInterfaceProcessor__new_1(p_collidableDestroyableDamageableLayer int64) int64 {
    SpecialStrafeLeftGameInputInterfaceProcessor__clinit()
    var this int64 = jnew(jcid_SpecialStrafeLeftGameInputInterfaceProcessor, jsize_SpecialStrafeLeftGameInputInterfaceProcessor)
    _ = this
    SpecialStrafeLeftGameInputInterfaceProcessor__init_1(this, p_collidableDestroyableDamageableLayer)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SpecialStrafeLeftGameInputInterfaceProcessor__m_processEvent_2__pOO(this int64, p_allbinaryLayerManager int64, p_gameKeyEvent int64) int64 {
    var l_allbinaryLayerManager int64 = p_allbinaryLayerManager
    _ = l_allbinaryLayerManager
    var l_gameKeyEvent int64 = p_gameKeyEvent
    _ = l_gameKeyEvent
        jm_strafeLeft_0(SpecialStrafeLeftGameInputInterfaceProcessor__uget_specialGameInputInterface(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

