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
// jpackage org.allbinary.game.combat.destroy.event

// jclass DestroyedEvent extends AllBinaryEventObject
// jfield DestroyedEvent allBinaryGameCanvas allBinaryLayerInterface
var DestroyedEvent__sinit int64 = 0
func DestroyedEvent__clinit() int64 {
    if (DestroyedEvent__sinit != 0) {
        return 0
    }
    DestroyedEvent__sinit = 1
    AllBinaryEventObject__clinit()
    return 0
    return 0
}
func DestroyedEvent__initFields(this int64) int64 {
    DestroyedEvent__uset_allBinaryGameCanvas(this, NullGameCanvas__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    DestroyedEvent__uset_allBinaryLayerInterface(this, AllBinaryLayer__sget_NULL_ALLBINARY_LAYER())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DestroyedEvent__init_1(this int64, p_combatGameCanvas int64) int64 {
    var l_combatGameCanvas int64 = p_combatGameCanvas
    _ = l_combatGameCanvas
        AllBinaryEventObject__init_1(this, DestroyedEventHandler__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
        DestroyedEvent__initFields(this)
        jm_setAllBinaryGameCanvas_1__hO__xAllBinaryGameCanvas(this, l_combatGameCanvas)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DestroyedEvent__new_1(p_combatGameCanvas int64) int64 {
    DestroyedEvent__clinit()
    var this int64 = jnew(jcid_DestroyedEvent, jsize_DestroyedEvent)
    _ = this
    DestroyedEvent__init_1(this, p_combatGameCanvas)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DestroyedEvent__m_getAllBinaryGameCanvas_0(this int64) int64 {
        return DestroyedEvent__uget_allBinaryGameCanvas(this)
    return 0
    return 0
}
func DestroyedEvent__m_getLayerInterface_0(this int64) int64 {
        return DestroyedEvent__uget_allBinaryLayerInterface(this)
    return 0
    return 0
}
func DestroyedEvent__m_setAllBinaryGameCanvas_1__pO(this int64, p_allBinaryGameCanvas int64) int64 {
    var l_allBinaryGameCanvas int64 = p_allBinaryGameCanvas
    _ = l_allBinaryGameCanvas
        DestroyedEvent__uset_allBinaryGameCanvas(this, l_allBinaryGameCanvas)
    return 0
    return 0
}
func DestroyedEvent__m_setLayerInterfaceForCircularStaticPool_1__pO(this int64, p_allBinaryLayerInterface int64) int64 {
    var l_allBinaryLayerInterface int64 = p_allBinaryLayerInterface
    _ = l_allBinaryLayerInterface
        DestroyedEvent__uset_allBinaryLayerInterface(this, l_allBinaryLayerInterface)
    return 0
    return 0
}
func DestroyedEvent__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d9e8dfff8a6e, "DestroyedEvent: \x0a"))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_2d17b153c648, "AllBinaryLayerInterface: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(DestroyedEvent__uget_allBinaryLayerInterface(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_83f5faf5005d, "\x0aAllBinaryGameCanvas: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(StringUtil__s_getInstance_0(), jm_getAllBinaryGameCanvas_0(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_d9e8dfff8a6e int64 = 0
var jls_2d17b153c648 int64 = 0
var jls_83f5faf5005d int64 = 0

