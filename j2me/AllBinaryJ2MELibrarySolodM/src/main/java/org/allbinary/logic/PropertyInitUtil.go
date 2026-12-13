// 
// AllBinary Open License Version 1 
// Copyright (c) 2026 AllBinary 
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
// jpackage org.allbinary.logic

// jclass PropertyInitUtil extends Object
var PropertyInitUtil__sinit int64 = 0
var PropertyInitUtil__sv_instance int64 = 0
func PropertyInitUtil__sget_instance() int64 {
    PropertyInitUtil__clinit()
    return PropertyInitUtil__sv_instance
    return 0
}
func PropertyInitUtil__sset_instance(v int64) int64 {
    PropertyInitUtil__clinit()
    PropertyInitUtil__sv_instance = v
    return v
    return 0
}
func PropertyInitUtil__clinit() int64 {
    if (PropertyInitUtil__sinit != 0) {
        return 0
    }
    PropertyInitUtil__sinit = 1
    Object__clinit()
    PropertyInitUtil__sv_instance = PropertyInitUtil__new_0()
    return 0
    return 0
}
func PropertyInitUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func PropertyInitUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PropertyInitUtil__initFields(this)
    return 0
}
func PropertyInitUtil__new_0() int64 {
    PropertyInitUtil__clinit()
    var this int64 = jnew(jcid_PropertyInitUtil, jsize_PropertyInitUtil)
    _ = this
    PropertyInitUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PropertyInitUtil__s_getInstance_1__pI(p_value int64) int64 {
    PropertyInitUtil__clinit()
    var l_value int64 = p_value
    _ = l_value
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        var l_logUtil int64 = LogUtil__s_getInstance_0()
        _ = l_logUtil
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS__xString_LogUtil_String(l_logUtil, jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_9adc559bb924, "PropertyInitUtil: ")), l_value)), l_logUtil, jgetf_CONSTRUCTOR(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        return PropertyInitUtil__sget_instance()
    return 0
    return 0
}
var jls_9adc559bb924 int64 = 0

