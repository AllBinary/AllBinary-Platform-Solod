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
// jpackage org.allbinary.game.ag.ai

// jclass BasicProbabilityAIDataFactory extends Object
var BasicProbabilityAIDataFactory__sinit int64 = 0
func BasicProbabilityAIDataFactory__clinit() int64 {
    if (BasicProbabilityAIDataFactory__sinit != 0) {
        return 0
    }
    BasicProbabilityAIDataFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BasicProbabilityAIDataFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func BasicProbabilityAIDataFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BasicProbabilityAIDataFactory__initFields(this)
    return 0
}
func BasicProbabilityAIDataFactory__new_0() int64 {
    BasicProbabilityAIDataFactory__clinit()
    var this int64 = jnew(jcid_BasicProbabilityAIDataFactory, jsize_BasicProbabilityAIDataFactory)
    _ = this
    BasicProbabilityAIDataFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicProbabilityAIDataFactory__m_getInstance_0(this int64) int64 {
        var l_likelyhoodIntegerArray int64 = jr_newArray2(ji(Canvas__sget_KEY_NUM9() + 1), 2)
        _ = l_likelyhoodIntegerArray
        if (jexc != 0) {
    return 0
    }
        var l_smallIntegerSingletonFactory int64 = SmallIntegerSingletonFactory__s_getInstance_0()
        _ = l_smallIntegerSingletonFactory
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_UP()), 0, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_UP()), 1, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 10))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_DOWN()), 0, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 10))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_DOWN()), 1, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 14))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_LEFT()), 0, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 14))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_LEFT()), 1, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 18))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_RIGHT()), 0, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 18))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_RIGHT()), 1, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 22))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_KEY_NUM7()), 0, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 22))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_KEY_NUM7()), 1, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 26))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_KEY_NUM9()), 0, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 26))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_KEY_NUM9()), 1, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 30))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_KEY_NUM1()), 0, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 30))
        if (jexc != 0) {
    return 0
    }
        jr_aset(jr_aget(l_likelyhoodIntegerArray, Canvas__sget_KEY_NUM1()), 1, jm_getAt_1__hI(l_smallIntegerSingletonFactory, 40))
        if (jexc != 0) {
    return 0
    }
        var l_repeatLikelyhoodIntegerArray int64 = jr_newArray(ji(Canvas__sget_KEY_NUM9() + 1))
        _ = l_repeatLikelyhoodIntegerArray
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_repeatLikelyhoodIntegerArray, Canvas__sget_UP(), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_repeatLikelyhoodIntegerArray, Canvas__sget_DOWN(), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_repeatLikelyhoodIntegerArray, Canvas__sget_LEFT(), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_repeatLikelyhoodIntegerArray, Canvas__sget_RIGHT(), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_repeatLikelyhoodIntegerArray, Canvas__sget_KEY_NUM7(), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_repeatLikelyhoodIntegerArray, Canvas__sget_KEY_NUM9(), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0))
        if (jexc != 0) {
    return 0
    }
        jr_aset(l_repeatLikelyhoodIntegerArray, Canvas__sget_KEY_NUM1(), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 10))
        if (jexc != 0) {
    return 0
    }
        var l_inputProbability int64 = InputProbability__new_4(l_likelyhoodIntegerArray, l_repeatLikelyhoodIntegerArray, 42, NoTimeDelayHelper__sget_SINGLETON())
        _ = l_inputProbability
        if (jexc != 0) {
    return 0
    }
        return jm_toHashtable_0(l_inputProbability)
    return 0
    return 0
}

