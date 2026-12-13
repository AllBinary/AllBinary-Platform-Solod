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
// jpackage org.allbinary.game.input

// jclass PCGameKey extends Input
var PCGameKey__sinit int64 = 0
func PCGameKey__clinit() int64 {
    if (PCGameKey__sinit != 0) {
        return 0
    }
    PCGameKey__sinit = 1
    Input__clinit()
    return 0
    return 0
}
func PCGameKey__initFields(this int64) int64 {
    return 0
    return 0
}
func PCGameKey__init_2(this int64, p_keyCode int64, p_name int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
    var l_name int64 = p_name
    _ = l_name
        Input__init_2(this, l_keyCode, l_name)
        if (jexc != 0) {
    return 0
    }
        PCGameKey__initFields(this)
        var l_id int64 = jm_getId_0(this)
        _ = l_id
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_id >= 0)) {
            jm_add_2__hIO(InputFactory__s_getInstance_0(), l_id, this)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func PCGameKey__new_2(p_keyCode int64, p_name int64) int64 {
    PCGameKey__clinit()
    var this int64 = jnew(jcid_PCGameKey, jsize_PCGameKey)
    _ = this
    PCGameKey__init_2(this, p_keyCode, p_name)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PCGameKey__m_toString_0(this int64) int64 {
        return jr_concat(jr_literal(&jls_ba8d48803465, "PCGameKey: "), Input__m_toString_0(this))
    return 0
    return 0
}
func PCGameKey__s_getString_1__pI(p_keyCode int64) int64 {
    PCGameKey__clinit()
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
        var l_input int64 = jm_getInstanceById_1__hI(InputFactory__s_getInstance_0(), l_keyCode)
        _ = l_input
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_input != 0)) {
            return jm_getName_0(l_input)
        } else {
            return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
        }
    return 0
    return 0
}
var jls_ba8d48803465 int64 = 0

