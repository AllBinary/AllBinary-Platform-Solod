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
// jpackage org.allbinary.game.ai

// jclass BasicAI extends ArtificialIntelligence implements GameKeyEventSourceInterface
// jfield BasicAI logUtil commonStrings gameKeyEventFactory ownerLayerInterface gameInput lastKey
var BasicAI__sinit int64 = 0
var BasicAI__sv_AI_VISITOR int64 = 0
func BasicAI__sget_AI_VISITOR() int64 {
    BasicAI__clinit()
    return BasicAI__sv_AI_VISITOR
    return 0
}
func BasicAI__sset_AI_VISITOR(v int64) int64 {
    BasicAI__clinit()
    BasicAI__sv_AI_VISITOR = v
    return v
    return 0
}
var BasicAI__sv_ID int64 = 0
func BasicAI__sget_ID() int64 {
    BasicAI__clinit()
    return BasicAI__sv_ID
    return 0
}
func BasicAI__sset_ID(v int64) int64 {
    BasicAI__clinit()
    BasicAI__sv_ID = v
    return v
    return 0
}
func BasicAI__clinit() int64 {
    if (BasicAI__sinit != 0) {
        return 0
    }
    BasicAI__sinit = 1
    ArtificialIntelligence__clinit()
    BasicAI__sv_AI_VISITOR = jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 2)
    BasicAI__sv_ID = jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 1)
    return 0
    return 0
}
func BasicAI__initFields(this int64) int64 {
    BasicAI__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicAI__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicAI__uset_gameKeyEventFactory(this, GameKeyEventFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicAI__uset_lastKey(this, (-1))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicAI__init_2(this int64, p_ownerLayerInterface int64, p_gameInput int64) int64 {
    var l_ownerLayerInterface int64 = p_ownerLayerInterface
    _ = l_ownerLayerInterface
    var l_gameInput int64 = p_gameInput
    _ = l_gameInput
    ArtificialIntelligence__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicAI__initFields(this)
        BasicAI__uset_ownerLayerInterface(this, l_ownerLayerInterface)
        BasicAI__uset_gameInput(this, l_gameInput)
    return 0
    return 0
}
func BasicAI__new_2(p_ownerLayerInterface int64, p_gameInput int64) int64 {
    BasicAI__clinit()
    var this int64 = jnew(jcid_BasicAI, jsize_BasicAI)
    _ = this
    BasicAI__init_2(this, p_ownerLayerInterface, p_gameInput)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicAI__m_processAI_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
        jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(BasicAI__uget_commonStrings(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicAI__m_processKeyAI_1__pI(this int64, p_key int64) int64 {
    var l_key int64 = p_key
    _ = l_key
        if jt(jb(l_key != (-1))) {
            jm_add_1__hU(BasicAI__uget_gameInput(this), jm_getInstanceForKey_2__hOI(BasicAI__uget_gameKeyEventFactory(this), this, l_key))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BasicAI__m_setLastKey_1__pI(this int64, p_lastKey int64) int64 {
    var l_lastKey int64 = p_lastKey
    _ = l_lastKey
        BasicAI__uset_lastKey(this, l_lastKey)
    return 0
    return 0
}
func BasicAI__m_getLastKey_0(this int64) int64 {
        return BasicAI__uget_lastKey(this)
    return 0
    return 0
}
func BasicAI__m_getOwnerLayerInterface_0(this int64) int64 {
        return BasicAI__uget_ownerLayerInterface(this)
    return 0
    return 0
}
func BasicAI__m_getGameInput_0(this int64) int64 {
        return BasicAI__uget_gameInput(this)
    return 0
    return 0
}
func BasicAI__m_getName_0(this int64) int64 {
        return jm_getName_0(jr_classObject(jclass(this)))
    return 0
    return 0
}
func BasicAI__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(CommonSeps__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_383af6f129d4, " LastKey: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, CanvasUtil__s_getKeyName_1__hI(jm_getLastKey_0(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
func BasicAI__m_getSourceId_0(this int64) int64 {
        return 1
    return 0
    return 0
}
var jls_383af6f129d4 int64 = 0

