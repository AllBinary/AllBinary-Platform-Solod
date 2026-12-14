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

// jclass Log extends Object
// jfield Log logFormatUtil specialMessage anyType functionName exception
var Log__sinit int64 = 0
func Log__clinit() int64 {
    if (Log__sinit != 0) {
        return 0
    }
    Log__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func Log__initFields(this int64) int64 {
    Log__uset_logFormatUtil(this, LogFormatUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func Log__init_4(this int64, p_specialMessage int64, p_anyType int64, p_functionName int64, p_exception int64) int64 {
    var l_specialMessage int64 = p_specialMessage
    _ = l_specialMessage
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_functionName int64 = p_functionName
    _ = l_functionName
    var l_exception int64 = p_exception
    _ = l_exception
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    Log__initFields(this)
        Log__uset_specialMessage(this, l_specialMessage)
        Log__uset_anyType(this, l_anyType)
        Log__uset_functionName(this, l_functionName)
        Log__uset_exception(this, l_exception)
    return 0
    return 0
}
func Log__new_4(p_specialMessage int64, p_anyType int64, p_functionName int64, p_exception int64) int64 {
    Log__clinit()
    var this int64 = jnew(jcid_Log, jsize_Log)
    _ = this
    Log__init_4(this, p_specialMessage, p_anyType, p_functionName, p_exception)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Log__m_getSpecialMessage_0(this int64) int64 {
        return Log__uget_specialMessage(this)
    return 0
    return 0
}
func Log__m_getObject_0(this int64) int64 {
        return Log__uget_anyType(this)
    return 0
    return 0
}
func Log__m_getFunctionName_0(this int64) int64 {
        return Log__uget_functionName(this)
    return 0
    return 0
}
func Log__m_getThrowable_0(this int64) int64 {
        return Log__uget_exception(this)
    return 0
    return 0
}
func Log__m_toString_0(this int64) int64 {
        var l_className int64 = jgetf_EMPTY(CommonStrings__s_getInstance_0())
        _ = l_className
        if (jexc != 0) {
    return 0
    }
        var l_clazz int64 = jr_classObject(jclass(Log__uget_anyType(this)))
        _ = l_clazz
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_getName_0(l_clazz) != 0)) {
            l_className = jm_getName_0(l_clazz)
            if (jexc != 0) {
    return 0
    }
        }
        return jm_get_4__hSSSO(Log__uget_logFormatUtil(this), l_className, Log__uget_functionName(this), Log__uget_specialMessage(this), Log__uget_exception(this))
    return 0
    return 0
}

