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
// jpackage org.allbinary.game.paint.help

// jclass BasicInputMappingHelpPaintable extends HelpPaintable
// jfield BasicInputMappingHelpPaintable gameInputMappingArray NONE
var BasicInputMappingHelpPaintable__sinit int64 = 0
func BasicInputMappingHelpPaintable__clinit() int64 {
    if (BasicInputMappingHelpPaintable__sinit != 0) {
        return 0
    }
    BasicInputMappingHelpPaintable__sinit = 1
    HelpPaintable__clinit()
    return 0
    return 0
}
func BasicInputMappingHelpPaintable__initFields(this int64) int64 {
    BasicInputMappingHelpPaintable__uset_NONE(this, jgetf_NONE(GameKeyFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicInputMappingHelpPaintable__init_2(this int64, p_gameInputMappingArray int64, p_basicColor int64) int64 {
    var l_gameInputMappingArray int64 = p_gameInputMappingArray
    _ = l_gameInputMappingArray
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        HelpPaintable__init_3(this, jr_literal(&jls_2472f1c7bb20, "Help Screen"), jgetf_BLACK(BasicColorFactory__s_getInstance_0()), l_basicColor)
        if (jexc != 0) {
    return 0
    }
        BasicInputMappingHelpPaintable__initFields(this)
        BasicInputMappingHelpPaintable__uset_gameInputMappingArray(this, l_gameInputMappingArray)
        jm_update_2__hOO(this, BasicInputMappingHelpPaintable__uget_NONE(this), BasicInputMappingHelpPaintable__uget_NONE(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicInputMappingHelpPaintable__new_2(p_gameInputMappingArray int64, p_basicColor int64) int64 {
    BasicInputMappingHelpPaintable__clinit()
    var this int64 = jnew(jcid_BasicInputMappingHelpPaintable, jsize_BasicInputMappingHelpPaintable)
    _ = this
    BasicInputMappingHelpPaintable__init_2(this, p_gameInputMappingArray, p_basicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicInputMappingHelpPaintable__m_update_2__pOO(this int64, p_selectedGameKey int64, p_selectedInput int64) int64 {
    var l_selectedGameKey int64 = p_selectedGameKey
    _ = l_selectedGameKey
    var l_selectedInput int64 = p_selectedInput
    _ = l_selectedInput
        var l_gameKeyMapping int64 = jm_getPersistentInputMappingInstance_0(PlatformInputMappingFactory__s_getInstance_0())
        _ = l_gameKeyMapping
        if (jexc != 0) {
    return 0
    }
        var l_EQUAL int64 = jr_literal(&jls_e0694bf90c47, " = ")
        _ = l_EQUAL
        var l_stringMaker int64 = StringMaker__new_0()
        _ = l_stringMaker
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(BasicInputMappingHelpPaintable__uget_gameInputMappingArray(this))
        _ = l_size
        var l_keyInfo int64 = jr_newArray(l_size)
        _ = l_keyInfo
        if (jexc != 0) {
    return 0
    }
        var l_gameInputMapping int64 = 0
        _ = l_gameInputMapping
        var l_gameKey int64 = 0
        _ = l_gameKey
        var l_list int64 = 0
        _ = l_list
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69264 bool = true
_ = jfirst_N69264
            for {
                if (!jfirst_N69264) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69264 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_gameInputMapping = jr_aget(BasicInputMappingHelpPaintable__uget_gameInputMappingArray(this), l_index)
            if (jexc != 0) {
    break
    }
            l_gameKey = jm_getGameKey_0(l_gameInputMapping)
            if (jexc != 0) {
    break
    }
            l_list = jm_getMappedInput_1__hO__xGameKey(jm_getInputMapping_0(l_gameKeyMapping), l_gameKey)
            if (jexc != 0) {
    break
    }
            jm_delete_2__hII(l_stringMaker, 0, jm_length_0(l_stringMaker))
            if (jexc != 0) {
    break
    }
            jr_aset(l_keyInfo, l_index, jm_toString_0(jm_append_1__hO(jm_append_1__hS(jm_append_1__hS(l_stringMaker, jm_getName_0(l_gameInputMapping)), l_EQUAL), jm_get_1__hO__xBasicArrayList(this, l_list))))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        HelpPaintable__m_setInputInfoP_1__hA__xStringA(this, l_keyInfo)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicInputMappingHelpPaintable__m_get_1__pO(this int64, p_keyList int64) int64 {
    var l_keyList int64 = p_keyList
    _ = l_keyList
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        var l_AND int64 = jr_literal(&jls_b6b244fbce45, "and ")
        _ = l_AND
        var l_key int64 = 0
        _ = l_key
        var l_size int64 = jm_size_0(l_keyList)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69939 bool = true
_ = jfirst_N69939
            for {
                if (!jfirst_N69939) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69939 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_key = jr_aget(jgetf_objectArray(l_keyList), l_index)
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jm_getName_0(l_key))
            if (jexc != 0) {
    break
    }
            if jt(jb(ji(l_index + 1) < jm_size_0(l_keyList))) {
                if jt(jb(jm_size_0(l_keyList) == 2)) {
                    jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jgetf_SPACE(l_commonSeps)), l_AND)
                    if (jexc != 0) {
    break
    }
                } else {
                    if jt(jb(ji(l_index + 2) == jm_size_0(l_keyList))) {
                        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonSeps))
                        if (jexc != 0) {
    break
    }
                        jm_append_1__hS(l_stringBuffer, l_AND)
                        if (jexc != 0) {
    break
    }
                    } else {
                        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonSeps))
                        if (jexc != 0) {
    break
    }
                    }
                }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_2472f1c7bb20 int64 = 0
var jls_e0694bf90c47 int64 = 0
var jls_b6b244fbce45 int64 = 0

