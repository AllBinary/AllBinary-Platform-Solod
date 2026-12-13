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
// jpackage org.allbinary.business.error

// jclass ErrorData extends Object
// jfield ErrorData NAME TEXT
var ErrorData__sinit int64 = 0
var ErrorData__sv_instance int64 = 0
func ErrorData__sget_instance() int64 {
    ErrorData__clinit()
    return ErrorData__sv_instance
    return 0
}
func ErrorData__sset_instance(v int64) int64 {
    ErrorData__clinit()
    ErrorData__sv_instance = v
    return v
    return 0
}
func ErrorData__clinit() int64 {
    if (ErrorData__sinit != 0) {
        return 0
    }
    ErrorData__sinit = 1
    Object__clinit()
    ErrorData__sv_instance = ErrorData__new_0()
    return 0
    return 0
}
func ErrorData__initFields(this int64) int64 {
    ErrorData__uset_NAME(this, jr_literal(&jls_bbdaf9edb953, "ERROR_NAME"))
    if (jexc != 0) {
        return 0
    }
    ErrorData__uset_TEXT(this, jr_literal(&jls_889bfdc7d941, "ERROR_TEXT"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ErrorData__s_getInstance_0() int64 {
    ErrorData__clinit()
        return ErrorData__sget_instance()
    return 0
    return 0
}
func ErrorData__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ErrorData__initFields(this)
    return 0
    return 0
}
func ErrorData__new_0() int64 {
    ErrorData__clinit()
    var this int64 = jnew(jcid_ErrorData, jsize_ErrorData)
    _ = this
    ErrorData__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_bbdaf9edb953 int64 = 0
var jls_889bfdc7d941 int64 = 0

