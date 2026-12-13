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

// jclass SpecialAnalogRightGameInputProcessor extends SpecialGameInputProcessor
var SpecialAnalogRightGameInputProcessor__sinit int64 = 0
func SpecialAnalogRightGameInputProcessor__clinit() int64 {
    if (SpecialAnalogRightGameInputProcessor__sinit != 0) {
        return 0
    }
    SpecialAnalogRightGameInputProcessor__sinit = 1
    SpecialGameInputProcessor__clinit()
    return 0
    return 0
}
func SpecialAnalogRightGameInputProcessor__initFields(this int64) int64 {
    return 0
    return 0
}
func SpecialAnalogRightGameInputProcessor__init_1(this int64, p_collidableDestroyableDamageableLayer int64) int64 {
    var l_collidableDestroyableDamageableLayer int64 = p_collidableDestroyableDamageableLayer
    _ = l_collidableDestroyableDamageableLayer
        SpecialGameInputProcessor__init_1(this, l_collidableDestroyableDamageableLayer)
        if (jexc != 0) {
    return 0
    }
        SpecialAnalogRightGameInputProcessor__initFields(this)
    return 0
    return 0
}
func SpecialAnalogRightGameInputProcessor__new_1(p_collidableDestroyableDamageableLayer int64) int64 {
    SpecialAnalogRightGameInputProcessor__clinit()
    var this int64 = jnew(jcid_SpecialAnalogRightGameInputProcessor, jsize_SpecialAnalogRightGameInputProcessor)
    _ = this
    SpecialAnalogRightGameInputProcessor__init_1(this, p_collidableDestroyableDamageableLayer)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SpecialAnalogRightGameInputProcessor__m_processAnalog_3__pOOI(this int64, p_allbinaryLayerManager int64, p_gameKeyEvent int64, p_xAnalogValue int64) int64 {
    var l_allbinaryLayerManager int64 = p_allbinaryLayerManager
    _ = l_allbinaryLayerManager
    var l_gameKeyEvent int64 = p_gameKeyEvent
    _ = l_gameKeyEvent
    var l_xAnalogValue int64 = p_xAnalogValue
    _ = l_xAnalogValue
        jm_rightAnalog_1__hI(SpecialAnalogRightGameInputProcessor__uget_collidableDestroyableDamageableLayer(this), l_xAnalogValue)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

