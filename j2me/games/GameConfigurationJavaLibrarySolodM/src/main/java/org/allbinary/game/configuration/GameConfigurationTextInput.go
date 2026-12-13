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
// jpackage org.allbinary.game.configuration

// jclass GameConfigurationTextInput extends Object
// jfield GameConfigurationTextInput label text
var GameConfigurationTextInput__sinit int64 = 0
var GameConfigurationTextInput__sv_hashtable int64 = 0
func GameConfigurationTextInput__sget_hashtable() int64 {
    GameConfigurationTextInput__clinit()
    return GameConfigurationTextInput__sv_hashtable
    return 0
}
func GameConfigurationTextInput__sset_hashtable(v int64) int64 {
    GameConfigurationTextInput__clinit()
    GameConfigurationTextInput__sv_hashtable = v
    return v
    return 0
}
var GameConfigurationTextInput__sv_SIMULATOR_IP int64 = 0
func GameConfigurationTextInput__sget_SIMULATOR_IP() int64 {
    GameConfigurationTextInput__clinit()
    return GameConfigurationTextInput__sv_SIMULATOR_IP
    return 0
}
func GameConfigurationTextInput__sset_SIMULATOR_IP(v int64) int64 {
    GameConfigurationTextInput__clinit()
    GameConfigurationTextInput__sv_SIMULATOR_IP = v
    return v
    return 0
}
var GameConfigurationTextInput__sv_SIMULATOR_PORT int64 = 0
func GameConfigurationTextInput__sget_SIMULATOR_PORT() int64 {
    GameConfigurationTextInput__clinit()
    return GameConfigurationTextInput__sv_SIMULATOR_PORT
    return 0
}
func GameConfigurationTextInput__sset_SIMULATOR_PORT(v int64) int64 {
    GameConfigurationTextInput__clinit()
    GameConfigurationTextInput__sv_SIMULATOR_PORT = v
    return v
    return 0
}
func GameConfigurationTextInput__clinit() int64 {
    if (GameConfigurationTextInput__sinit != 0) {
        return 0
    }
    GameConfigurationTextInput__sinit = 1
    Object__clinit()
    GameConfigurationTextInput__sv_hashtable = jm_createHashtable_0(StdUtil__s_getInstance_0())
    GameConfigurationTextInput__sv_SIMULATOR_IP = GameConfigurationTextInput__new_2(jr_literal(&jls_f961674865d0, "IP: "), jr_literal(&jls_14829e61471b, "192.168.1.3"))
    GameConfigurationTextInput__sv_SIMULATOR_PORT = GameConfigurationTextInput__new_2(jr_literal(&jls_2315e1d3ce90, "Port: "), jr_literal(&jls_dd5b728cb51f, "8010"))
    return 0
    return 0
}
func GameConfigurationTextInput__initFields(this int64) int64 {
    GameConfigurationTextInput__uset_label(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    GameConfigurationTextInput__uset_text(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameConfigurationTextInput__init_2(this int64, p_label int64, p_text int64) int64 {
    var l_label int64 = p_label
    _ = l_label
    var l_text int64 = p_text
    _ = l_text
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameConfigurationTextInput__initFields(this)
        jm_setText_1__hS(this, l_text)
        if (jexc != 0) {
    return 0
    }
        jm_setLabel_1__hS(this, l_label)
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hOO(GameConfigurationTextInput__sget_hashtable(), jm_getLabel_0(this), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameConfigurationTextInput__new_2(p_label int64, p_text int64) int64 {
    GameConfigurationTextInput__clinit()
    var this int64 = jnew(jcid_GameConfigurationTextInput, jsize_GameConfigurationTextInput)
    _ = this
    GameConfigurationTextInput__init_2(this, p_label, p_text)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameConfigurationTextInput__s_update_1__pO(p_textField int64) int64 {
    GameConfigurationTextInput__clinit()
    var l_textField int64 = p_textField
    _ = l_textField
        var l_anyType int64 = jm_getLabel_0(l_textField)
        _ = l_anyType
        if (jexc != 0) {
    return 0
    }
        var l_gameConfigurationTextInput int64 = jm_get_1__hO__xAny(GameConfigurationTextInput__sget_hashtable(), l_anyType)
        _ = l_gameConfigurationTextInput
        if (jexc != 0) {
    return 0
    }
        jm_setText_1__hS(l_gameConfigurationTextInput, jm_getString_0(l_textField))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameConfigurationTextInput__m_setText_1__pS(this int64, p_text int64) int64 {
    var l_text int64 = p_text
    _ = l_text
        GameConfigurationTextInput__uset_text(this, l_text)
    return 0
    return 0
}
func GameConfigurationTextInput__m_getText_0(this int64) int64 {
        return GameConfigurationTextInput__uget_text(this)
    return 0
    return 0
}
func GameConfigurationTextInput__m_setLabel_1__pS(this int64, p_label int64) int64 {
    var l_label int64 = p_label
    _ = l_label
        GameConfigurationTextInput__uset_label(this, l_label)
    return 0
    return 0
}
func GameConfigurationTextInput__m_getLabel_0(this int64) int64 {
        return GameConfigurationTextInput__uget_label(this)
    return 0
    return 0
}
func GameConfigurationTextInput__s_getHashtable_0() int64 {
    GameConfigurationTextInput__clinit()
        return GameConfigurationTextInput__sget_hashtable()
    return 0
    return 0
}
var jls_f961674865d0 int64 = 0
var jls_14829e61471b int64 = 0
var jls_2315e1d3ce90 int64 = 0
var jls_dd5b728cb51f int64 = 0

