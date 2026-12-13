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
// jpackage org.allbinary.logic.communication.log

// jclass LogFormatUtil extends Object
// jfield LogFormatUtil timeStampUtil commonSeps NONE LOG_ERROR EMPTY STACK_TRACE TIME CLASS_NAME FUNCTION_CALL SPECIAL_MESSAGE stringUtil exceptionUtil nullUtil
var LogFormatUtil__sinit int64 = 0
var LogFormatUtil__sv_instance int64 = 0
func LogFormatUtil__sget_instance() int64 {
    LogFormatUtil__clinit()
    return LogFormatUtil__sv_instance
    return 0
}
func LogFormatUtil__sset_instance(v int64) int64 {
    LogFormatUtil__clinit()
    LogFormatUtil__sv_instance = v
    return v
    return 0
}
func LogFormatUtil__clinit() int64 {
    if (LogFormatUtil__sinit != 0) {
        return 0
    }
    LogFormatUtil__sinit = 1
    Object__clinit()
    LogFormatUtil__sv_instance = LogFormatUtil__new_0()
    return 0
    return 0
}
func LogFormatUtil__initFields(this int64) int64 {
    LogFormatUtil__uset_timeStampUtil(this, TimeStampUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    LogFormatUtil__uset_commonSeps(this, CommonSeps__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    LogFormatUtil__uset_NONE(this, jr_literal(&jls_fa1f59a407fd, "None"))
    if (jexc != 0) {
        return 0
    }
    LogFormatUtil__uset_LOG_ERROR(this, jr_literal(&jls_5f003d501a06, "\x0aLog-Error: "))
    if (jexc != 0) {
        return 0
    }
    LogFormatUtil__uset_EMPTY(this, jr_literal(&jls_67022915bc50, "Empty"))
    if (jexc != 0) {
        return 0
    }
    LogFormatUtil__uset_STACK_TRACE(this, jr_literal(&jls_a0a14de1f12d, "\x0aStack Trace: "))
    if (jexc != 0) {
        return 0
    }
    LogFormatUtil__uset_TIME(this, jr_literal(&jls_d6990a8cc7e1, "Time: "))
    if (jexc != 0) {
        return 0
    }
    LogFormatUtil__uset_CLASS_NAME(this, jgetf_SPACE(LogFormatUtil__uget_commonSeps(this)))
    if (jexc != 0) {
        return 0
    }
    LogFormatUtil__uset_FUNCTION_CALL(this, jgetf_COLON_SEP(CommonLabels__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    LogFormatUtil__uset_SPECIAL_MESSAGE(this, jr_literal(&jls_eeb158a3857a, "> "))
    if (jexc != 0) {
        return 0
    }
    LogFormatUtil__uset_stringUtil(this, StringUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    LogFormatUtil__uset_exceptionUtil(this, ExceptionUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    LogFormatUtil__uset_nullUtil(this, NullUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LogFormatUtil__s_getInstance_0() int64 {
    LogFormatUtil__clinit()
        return LogFormatUtil__sget_instance()
    return 0
    return 0
}
func LogFormatUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LogFormatUtil__initFields(this)
    return 0
    return 0
}
func LogFormatUtil__new_0() int64 {
    LogFormatUtil__clinit()
    var this int64 = jnew(jcid_LogFormatUtil, jsize_LogFormatUtil)
    _ = this
    LogFormatUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LogFormatUtil__m_get_4__pSSSO(this int64, p_className int64, p_functionName int64, p_specialMessage int64, p_exception int64) int64 {
    var l_className int64 = p_className
    _ = l_className
    var l_functionName int64 = p_functionName
    _ = l_functionName
    var l_specialMessage int64 = p_specialMessage
    _ = l_specialMessage
    var l_exception int64 = p_exception
    _ = l_exception
        var l_stringBuffer int64 = jm_getF_2__hSS(this, l_className, l_functionName)
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1(l_stringBuffer, jr_strOf(jm_getO_1__hO__xAny(this, l_exception)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, LogFormatUtil__uget_SPECIAL_MESSAGE(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, l_specialMessage)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(LogFormatUtil__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
func LogFormatUtil__m_getS_3__pSSS(this int64, p_className int64, p_functionName int64, p_specialMessage int64) int64 {
    var l_className int64 = p_className
    _ = l_className
    var l_functionName int64 = p_functionName
    _ = l_functionName
    var l_specialMessage int64 = p_specialMessage
    _ = l_specialMessage
        var l_stringBuffer int64 = jm_getF_2__hSS(this, l_className, l_functionName)
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, LogFormatUtil__uget_SPECIAL_MESSAGE(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, l_specialMessage)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(LogFormatUtil__uget_commonSeps(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
func LogFormatUtil__m_getF_2__pSS(this int64, p_className int64, p_functionName int64) int64 {
    var l_className int64 = p_className
    _ = l_className
    var l_functionName int64 = p_functionName
    _ = l_functionName
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, LogFormatUtil__uget_TIME(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getAsString_0(LogFormatUtil__uget_timeStampUtil(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, LogFormatUtil__uget_CLASS_NAME(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, l_className)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, LogFormatUtil__uget_FUNCTION_CALL(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, l_functionName)
        if (jexc != 0) {
    return 0
    }
        return l_stringBuffer
    return 0
    return 0
}
func LogFormatUtil__m_getO_1__pO(this int64, p_exception int64) int64 {
    var l_exception int64 = p_exception
    _ = l_exception
        if jt(jb(l_exception != jgetf_NULL_OBJECT(LogFormatUtil__uget_nullUtil(this)))) {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, LogFormatUtil__uget_LOG_ERROR(this))
            if (jexc != 0) {
    return 0
    }
            var l_exceptionAsString int64 = jm_toString_0(l_exception)
            _ = l_exceptionAsString
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, l_exceptionAsString)
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, LogFormatUtil__uget_STACK_TRACE(this))
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_exception != jgetf_NULL_OBJECT(LogFormatUtil__uget_nullUtil(this)))) {
                jm_append_1__hS(l_stringBuffer, jm_getStackTrace_1__hO__xThrowable(LogFormatUtil__uget_exceptionUtil(this), l_exception))
                if (jexc != 0) {
    return 0
    }
            } else {
                jm_append_1__hS(l_stringBuffer, jgetf_NULL_STRING(LogFormatUtil__uget_stringUtil(this)))
                if (jexc != 0) {
    return 0
    }
            }
            return jm_toString_0(l_stringBuffer)
        } else {
            return jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
        }
    return 0
    return 0
}
var jls_fa1f59a407fd int64 = 0
var jls_5f003d501a06 int64 = 0
var jls_67022915bc50 int64 = 0
var jls_a0a14de1f12d int64 = 0
var jls_d6990a8cc7e1 int64 = 0
var jls_eeb158a3857a int64 = 0

