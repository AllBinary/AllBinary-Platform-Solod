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

// jclass InputProbability extends Object
// jfield InputProbability likelyhoodIntegerArray repeatLikelyhoodIntegerArray max timeDelayHelper
var InputProbability__sinit int64 = 0
var InputProbability__sv_INPUT_PROBABILITY int64 = 0
func InputProbability__sget_INPUT_PROBABILITY() int64 {
    InputProbability__clinit()
    return InputProbability__sv_INPUT_PROBABILITY
    return 0
}
func InputProbability__sset_INPUT_PROBABILITY(v int64) int64 {
    InputProbability__clinit()
    InputProbability__sv_INPUT_PROBABILITY = v
    return v
    return 0
}
func InputProbability__clinit() int64 {
    if (InputProbability__sinit != 0) {
        return 0
    }
    InputProbability__sinit = 1
    Object__clinit()
    InputProbability__sv_INPUT_PROBABILITY = jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), 0)
    return 0
    return 0
}
func InputProbability__initFields(this int64) int64 {
    return 0
    return 0
}
func InputProbability__init_4(this int64, p_likelyhoodIntegerArray int64, p_repeatLikelyhoodIntegerArray int64, p_max int64, p_timeDelayHelper int64) int64 {
    var l_likelyhoodIntegerArray int64 = p_likelyhoodIntegerArray
    _ = l_likelyhoodIntegerArray
    var l_repeatLikelyhoodIntegerArray int64 = p_repeatLikelyhoodIntegerArray
    _ = l_repeatLikelyhoodIntegerArray
    var l_max int64 = p_max
    _ = l_max
    var l_timeDelayHelper int64 = p_timeDelayHelper
    _ = l_timeDelayHelper
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    InputProbability__initFields(this)
        InputProbability__uset_likelyhoodIntegerArray(this, l_likelyhoodIntegerArray)
        InputProbability__uset_repeatLikelyhoodIntegerArray(this, l_repeatLikelyhoodIntegerArray)
        InputProbability__uset_max(this, l_max)
        InputProbability__uset_timeDelayHelper(this, l_timeDelayHelper)
    return 0
    return 0
}
func InputProbability__new_4(p_likelyhoodIntegerArray int64, p_repeatLikelyhoodIntegerArray int64, p_max int64, p_timeDelayHelper int64) int64 {
    InputProbability__clinit()
    var this int64 = jnew(jcid_InputProbability, jsize_InputProbability)
    _ = this
    InputProbability__init_4(this, p_likelyhoodIntegerArray, p_repeatLikelyhoodIntegerArray, p_max, p_timeDelayHelper)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func InputProbability__m_getLikelyhoodIntegerArray_0(this int64) int64 {
        return InputProbability__uget_likelyhoodIntegerArray(this)
    return 0
    return 0
}
func InputProbability__m_getRepeatLikelyhoodIntegerArray_0(this int64) int64 {
        return InputProbability__uget_repeatLikelyhoodIntegerArray(this)
    return 0
    return 0
}
func InputProbability__m_getMax_0(this int64) int64 {
        return InputProbability__uget_max(this)
    return 0
    return 0
}
func InputProbability__m_getTimeDelayHelper_0(this int64) int64 {
        return InputProbability__uget_timeDelayHelper(this)
    return 0
    return 0
}
func InputProbability__m_toHashtable_0(this int64) int64 {
        var l_hashtable int64 = jm_createHashtable_0(StdUtil__s_getInstance_0())
        _ = l_hashtable
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hOO(l_hashtable, InputProbability__sget_INPUT_PROBABILITY(), this)
        if (jexc != 0) {
    return 0
    }
        return l_hashtable
    return 0
    return 0
}

