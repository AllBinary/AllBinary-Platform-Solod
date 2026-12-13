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
// jpackage org.allbinary.logic.java.exception

// jclass ExceptionUtil extends Object
// jfield ExceptionUtil NONE
var ExceptionUtil__sinit int64 = 0
var ExceptionUtil__sv_instance int64 = 0
func ExceptionUtil__sget_instance() int64 {
    ExceptionUtil__clinit()
    return ExceptionUtil__sv_instance
    return 0
}
func ExceptionUtil__sset_instance(v int64) int64 {
    ExceptionUtil__clinit()
    ExceptionUtil__sv_instance = v
    return v
    return 0
}
var ExceptionUtil__sv_PRETEND_EXCEPTION int64 = 0
func ExceptionUtil__sget_PRETEND_EXCEPTION() int64 {
    ExceptionUtil__clinit()
    return ExceptionUtil__sv_PRETEND_EXCEPTION
    return 0
}
func ExceptionUtil__sset_PRETEND_EXCEPTION(v int64) int64 {
    ExceptionUtil__clinit()
    ExceptionUtil__sv_PRETEND_EXCEPTION = v
    return v
    return 0
}
func ExceptionUtil__clinit() int64 {
    if (ExceptionUtil__sinit != 0) {
        return 0
    }
    ExceptionUtil__sinit = 1
    Object__clinit()
    ExceptionUtil__sv_instance = ExceptionUtil__new_0()
    ExceptionUtil__sv_PRETEND_EXCEPTION = Exception__new_1(jr_literal(&jls_74204c90b8ef, "Not Really An Exception"))
    return 0
    return 0
}
func ExceptionUtil__initFields(this int64) int64 {
    ExceptionUtil__uset_NONE(this, jr_literal(&jls_a54617f020ac, "No Stack Trace"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ExceptionUtil__s_getInstance_0() int64 {
    ExceptionUtil__clinit()
        return ExceptionUtil__sget_instance()
    return 0
    return 0
}
func ExceptionUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ExceptionUtil__initFields(this)
    return 0
    return 0
}
func ExceptionUtil__new_0() int64 {
    ExceptionUtil__clinit()
    var this int64 = jnew(jcid_ExceptionUtil, jsize_ExceptionUtil)
    _ = this
    ExceptionUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ExceptionUtil__m_getStackTrace_1__pO(this int64, p_e int64) int64 {
    var l_e int64 = p_e
    _ = l_e
        if jt(jb(l_e != 0)) {
            var l_byteArrayOutputStream int64 = ByteArrayOutputStream__new_0()
            _ = l_byteArrayOutputStream
            if (jexc != 0) {
    return 0
    }
            var l_printStream int64 = PrintStream__new_1(l_byteArrayOutputStream)
            _ = l_printStream
            if (jexc != 0) {
    return 0
    }
            jm_printStackTrace_1__hO__xPrintStream(l_e, l_printStream)
            if (jexc != 0) {
    return 0
    }
            var l_output int64 = jm_toString_0(l_byteArrayOutputStream)
            _ = l_output
            if (jexc != 0) {
    return 0
    }
            return jr_newString1(l_output)
        }
        return ExceptionUtil__uget_NONE(this)
    return 0
    return 0
}
var jls_74204c90b8ef int64 = 0
var jls_a54617f020ac int64 = 0

