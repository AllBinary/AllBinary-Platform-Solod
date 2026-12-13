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

// jclass AnalogInputBuilder extends Object
var AnalogInputBuilder__sinit int64 = 0
var AnalogInputBuilder__sv_instance int64 = 0
func AnalogInputBuilder__sget_instance() int64 {
    AnalogInputBuilder__clinit()
    return AnalogInputBuilder__sv_instance
    return 0
}
func AnalogInputBuilder__sset_instance(v int64) int64 {
    AnalogInputBuilder__clinit()
    AnalogInputBuilder__sv_instance = v
    return v
    return 0
}
func AnalogInputBuilder__clinit() int64 {
    if (AnalogInputBuilder__sinit != 0) {
        return 0
    }
    AnalogInputBuilder__sinit = 1
    Object__clinit()
    AnalogInputBuilder__sv_instance = AnalogInputBuilder__new_0()
    return 0
    return 0
}
func AnalogInputBuilder__initFields(this int64) int64 {
    return 0
    return 0
}
func AnalogInputBuilder__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AnalogInputBuilder__initFields(this)
    return 0
}
func AnalogInputBuilder__new_0() int64 {
    AnalogInputBuilder__clinit()
    var this int64 = jnew(jcid_AnalogInputBuilder, jsize_AnalogInputBuilder)
    _ = this
    AnalogInputBuilder__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AnalogInputBuilder__s_getInstance_0() int64 {
    AnalogInputBuilder__clinit()
        return AnalogInputBuilder__sget_instance()
    return 0
    return 0
}
func AnalogInputBuilder__m_disable_2__pAO(this int64, p_inputProcessorArray int64, p_collidableDestroyableDamageableLayer int64) int64 {
    var l_inputProcessorArray int64 = p_inputProcessorArray
    _ = l_inputProcessorArray
    var l_collidableDestroyableDamageableLayer int64 = p_collidableDestroyableDamageableLayer
    _ = l_collidableDestroyableDamageableLayer
        jr_aset(l_inputProcessorArray, Canvas__sget_UP(), SpecialUpGameInputProcessor__new_1(l_collidableDestroyableDamageableLayer))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_inputProcessorArray, Canvas__sget_DOWN(), SpecialDownGameInputProcessor__new_1(l_collidableDestroyableDamageableLayer))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_inputProcessorArray, Canvas__sget_RIGHT(), SpecialRightGameInputProcessor__new_1(l_collidableDestroyableDamageableLayer))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_inputProcessorArray, Canvas__sget_LEFT(), SpecialLeftGameInputProcessor__new_1(l_collidableDestroyableDamageableLayer))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_inputProcessorArray, Canvas__sget_KEY_NUM0(), Special1GameInputProcessor__new_1(l_collidableDestroyableDamageableLayer))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_inputProcessorArray, Canvas__sget_KEY_NUM5(), Special3GameInputProcessor__new_1(l_collidableDestroyableDamageableLayer))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AnalogInputBuilder__m_enable_2__pAO(this int64, p_inputProcessorArray int64, p_collidableDestroyableDamageableLayer int64) int64 {
    var l_inputProcessorArray int64 = p_inputProcessorArray
    _ = l_inputProcessorArray
    var l_collidableDestroyableDamageableLayer int64 = p_collidableDestroyableDamageableLayer
    _ = l_collidableDestroyableDamageableLayer
        jr_aset(l_inputProcessorArray, Canvas__sget_UP(), SpecialAnalogUpGameInputProcessor__new_1(l_collidableDestroyableDamageableLayer))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_inputProcessorArray, Canvas__sget_DOWN(), SpecialAnalogDownGameInputProcessor__new_1(l_collidableDestroyableDamageableLayer))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_inputProcessorArray, Canvas__sget_RIGHT(), SpecialAnalogRightGameInputProcessor__new_1(l_collidableDestroyableDamageableLayer))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_inputProcessorArray, Canvas__sget_LEFT(), SpecialAnalogLeftGameInputProcessor__new_1(l_collidableDestroyableDamageableLayer))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_inputProcessorArray, Canvas__sget_KEY_NUM0(), SpecialAnalogLeftTriggerGameInputProcessor__new_1(l_collidableDestroyableDamageableLayer))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_inputProcessorArray, Canvas__sget_KEY_NUM5(), SpecialAnalogRightTriggerGameInputProcessor__new_1(l_collidableDestroyableDamageableLayer))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

