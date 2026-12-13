// 
// AllBinary Open License Version 1 
// Copyright (c) 2003 AllBinary 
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
// jpackage org.allbinary.game.layer

// jclass LayerUtil extends Object
var LayerUtil__sinit int64 = 0
var LayerUtil__sv_HASHTABLE int64 = 0
func LayerUtil__sget_HASHTABLE() int64 {
    LayerUtil__clinit()
    return LayerUtil__sv_HASHTABLE
    return 0
}
func LayerUtil__sset_HASHTABLE(v int64) int64 {
    LayerUtil__clinit()
    LayerUtil__sv_HASHTABLE = v
    return v
    return 0
}
func LayerUtil__clinit() int64 {
    if (LayerUtil__sinit != 0) {
        return 0
    }
    LayerUtil__sinit = 1
    Object__clinit()
    LayerUtil__sv_HASHTABLE = jr_literal(&jls_b496a295e407, "Hashtable: ")
    return 0
    return 0
}
func LayerUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func LayerUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LayerUtil__initFields(this)
    return 0
}
func LayerUtil__new_0() int64 {
    LayerUtil__clinit()
    var this int64 = jnew(jcid_LayerUtil, jsize_LayerUtil)
    _ = this
    LayerUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LayerUtil__s_toString_4__pOIII(p_hashtable int64, p_x int64, p_y int64, p_z int64) int64 {
    LayerUtil__clinit()
    var l_hashtable int64 = p_hashtable
    _ = l_hashtable
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        var l_positionStrings int64 = PositionStrings__s_getInstance_0()
        _ = l_positionStrings
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, LayerUtil__sget_HASHTABLE())
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO__xABHashtable(StringUtil__s_getInstance_0(), l_hashtable))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_X_LABEL(l_positionStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_x)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_Y_LABEL(l_positionStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_y)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_Z_LABEL(l_positionStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_z)
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_b496a295e407 int64 = 0

