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

// jclass LogFactory extends Object
var LogFactory__sinit int64 = 0
func LogFactory__clinit() int64 {
    if (LogFactory__sinit != 0) {
        return 0
    }
    LogFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func LogFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func LogFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LogFactory__initFields(this)
    return 0
}
func LogFactory__new_0() int64 {
    LogFactory__clinit()
    var this int64 = jnew(jcid_LogFactory, jsize_LogFactory)
    _ = this
    LogFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LogFactory__s_getInstanceD_0() int64 {
    LogFactory__clinit()
        var l_stringUtil int64 = StringUtil__s_getInstance_0()
        _ = l_stringUtil
        if (jexc != 0) {
    return 0
    }
        var l_nullUtil int64 = NullUtil__s_getInstance_0()
        _ = l_nullUtil
        if (jexc != 0) {
    return 0
    }
        return Log__new_4(jgetf_EMPTY_STRING(l_stringUtil), jgetf_NULL_OBJECT(l_nullUtil), jgetf_EMPTY_STRING(l_stringUtil), jgetf_NULL_OBJECT(l_nullUtil))
    return 0
    return 0
}
func LogFactory__s_getInstanceNoF_3__pSOO(p_specialMessage int64, p_anyType int64, p_exception int64) int64 {
    LogFactory__clinit()
    var l_specialMessage int64 = p_specialMessage
    _ = l_specialMessage
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_exception int64 = p_exception
    _ = l_exception
        return Log__new_4(l_specialMessage, l_anyType, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), l_exception)
    return 0
    return 0
}
func LogFactory__s_getInstance_4__pSOSO(p_specialMessage int64, p_anyType int64, p_functionName int64, p_exception int64) int64 {
    LogFactory__clinit()
    var l_specialMessage int64 = p_specialMessage
    _ = l_specialMessage
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_functionName int64 = p_functionName
    _ = l_functionName
    var l_exception int64 = p_exception
    _ = l_exception
        return Log__new_4(l_specialMessage, l_anyType, l_functionName, l_exception)
    return 0
    return 0
}
func LogFactory__s_getInstanceF_3__pSOS(p_specialMessage int64, p_anyType int64, p_functionName int64) int64 {
    LogFactory__clinit()
    var l_specialMessage int64 = p_specialMessage
    _ = l_specialMessage
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_functionName int64 = p_functionName
    _ = l_functionName
        var l_nullUtil int64 = NullUtil__s_getInstance_0()
        _ = l_nullUtil
        if (jexc != 0) {
    return 0
    }
        return Log__new_4(l_specialMessage, l_anyType, l_functionName, jgetf_NULL_OBJECT(l_nullUtil))
    return 0
    return 0
}

