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
// jpackage org.allbinary.logic.java.characters

// jclass CharacterSetData extends Object
// jfield CharacterSetData US_ASCII ISO_8859_1 UTF_8 UTF_16 UTF_16BE UTF_16LE
var CharacterSetData__sinit int64 = 0
var CharacterSetData__sv_instance int64 = 0
func CharacterSetData__sget_instance() int64 {
    CharacterSetData__clinit()
    return CharacterSetData__sv_instance
    return 0
}
func CharacterSetData__sset_instance(v int64) int64 {
    CharacterSetData__clinit()
    CharacterSetData__sv_instance = v
    return v
    return 0
}
func CharacterSetData__clinit() int64 {
    if (CharacterSetData__sinit != 0) {
        return 0
    }
    CharacterSetData__sinit = 1
    Object__clinit()
    CharacterSetData__sv_instance = CharacterSetData__new_0()
    return 0
    return 0
}
func CharacterSetData__initFields(this int64) int64 {
    CharacterSetData__uset_US_ASCII(this, jr_literal(&jls_fa265e9b5901, "US-ASCII"))
    if (jexc != 0) {
        return 0
    }
    CharacterSetData__uset_ISO_8859_1(this, jr_literal(&jls_f1a828714380, "ISO-8859-1"))
    if (jexc != 0) {
        return 0
    }
    CharacterSetData__uset_UTF_8(this, jr_literal(&jls_52cbbfbe0fa3, "UTF-8"))
    if (jexc != 0) {
        return 0
    }
    CharacterSetData__uset_UTF_16(this, jr_literal(&jls_ed19481b53bb, "UTF-16"))
    if (jexc != 0) {
        return 0
    }
    CharacterSetData__uset_UTF_16BE(this, jr_literal(&jls_d50ed80f264f, "UTF-16BE"))
    if (jexc != 0) {
        return 0
    }
    CharacterSetData__uset_UTF_16LE(this, jr_literal(&jls_b8f287fa2fff, "UTF-16LE"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CharacterSetData__s_getInstance_0() int64 {
    CharacterSetData__clinit()
        return CharacterSetData__sget_instance()
    return 0
    return 0
}
func CharacterSetData__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CharacterSetData__initFields(this)
    return 0
    return 0
}
func CharacterSetData__new_0() int64 {
    CharacterSetData__clinit()
    var this int64 = jnew(jcid_CharacterSetData, jsize_CharacterSetData)
    _ = this
    CharacterSetData__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_fa265e9b5901 int64 = 0
var jls_f1a828714380 int64 = 0
var jls_52cbbfbe0fa3 int64 = 0
var jls_ed19481b53bb int64 = 0
var jls_d50ed80f264f int64 = 0
var jls_b8f287fa2fff int64 = 0

