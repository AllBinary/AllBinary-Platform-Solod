// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.logic.communication.log.config.type

// jclass LogConfigTypeFactory extends Object
// jfield LogConfigTypeFactory NO_DESCRIPTION OS FACTORYERROR FILE FILEERROR IDLOGGING REPLACE REPLACE_INFO REPLACEERROR
var LogConfigTypeFactory__sinit int64 = 0
var LogConfigTypeFactory__sv_instance int64 = 0
func LogConfigTypeFactory__sget_instance() int64 {
    LogConfigTypeFactory__clinit()
    return LogConfigTypeFactory__sv_instance
    return 0
}
func LogConfigTypeFactory__sset_instance(v int64) int64 {
    LogConfigTypeFactory__clinit()
    LogConfigTypeFactory__sv_instance = v
    return v
    return 0
}
func LogConfigTypeFactory__clinit() int64 {
    if (LogConfigTypeFactory__sinit != 0) {
        return 0
    }
    LogConfigTypeFactory__sinit = 1
    Object__clinit()
    LogConfigTypeFactory__sv_instance = LogConfigTypeFactory__new_0()
    return 0
    return 0
}
func LogConfigTypeFactory__initFields(this int64) int64 {
    LogConfigTypeFactory__uset_NO_DESCRIPTION(this, jr_literal(&jls_17bdae099a0c, "No Description"))
    if (jexc != 0) {
        return 0
    }
    LogConfigTypeFactory__uset_OS(this, LogConfigType__new_2(jr_literal(&jls_0e15d3f4e162, "Operating System"), LogConfigTypeFactory__uget_NO_DESCRIPTION(this)))
    if (jexc != 0) {
        return 0
    }
    LogConfigTypeFactory__uset_FACTORYERROR(this, LogConfigType__new_2(jr_literal(&jls_da55d5ad0fe0, "Factory Error"), LogConfigTypeFactory__uget_NO_DESCRIPTION(this)))
    if (jexc != 0) {
        return 0
    }
    LogConfigTypeFactory__uset_FILE(this, LogConfigType__new_2(jr_literal(&jls_b1d675682928, "File"), LogConfigTypeFactory__uget_NO_DESCRIPTION(this)))
    if (jexc != 0) {
        return 0
    }
    LogConfigTypeFactory__uset_FILEERROR(this, LogConfigType__new_2(jr_literal(&jls_b8804642b8ad, "File Error"), LogConfigTypeFactory__uget_NO_DESCRIPTION(this)))
    if (jexc != 0) {
        return 0
    }
    LogConfigTypeFactory__uset_IDLOGGING(this, LogConfigType__new_2(jr_literal(&jls_29eb552709bf, "ID Logging"), LogConfigTypeFactory__uget_NO_DESCRIPTION(this)))
    if (jexc != 0) {
        return 0
    }
    LogConfigTypeFactory__uset_REPLACE(this, LogConfigType__new_2(jr_literal(&jls_7a7e7f1229f1, "Replace"), LogConfigTypeFactory__uget_NO_DESCRIPTION(this)))
    if (jexc != 0) {
        return 0
    }
    LogConfigTypeFactory__uset_REPLACE_INFO(this, LogConfigType__new_2(jr_literal(&jls_f1153e51b5af, "Replace Info"), LogConfigTypeFactory__uget_NO_DESCRIPTION(this)))
    if (jexc != 0) {
        return 0
    }
    LogConfigTypeFactory__uset_REPLACEERROR(this, LogConfigType__new_2(jr_literal(&jls_e56192523424, "Replace Error"), LogConfigTypeFactory__uget_NO_DESCRIPTION(this)))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LogConfigTypeFactory__s_getInstance_0() int64 {
    LogConfigTypeFactory__clinit()
        return LogConfigTypeFactory__sget_instance()
    return 0
    return 0
}
func LogConfigTypeFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LogConfigTypeFactory__initFields(this)
        jm_add_1__hO__xLogConfigType(LogConfigTypes__sget_LOGGING(), LogConfigTypeFactory__uget_OS(this))
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO(LogConfigTypes__sget_LOGGING(), LogConfigTypeFactory__uget_FACTORYERROR(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LogConfigTypeFactory__new_0() int64 {
    LogConfigTypeFactory__clinit()
    var this int64 = jnew(jcid_LogConfigTypeFactory, jsize_LogConfigTypeFactory)
    _ = this
    LogConfigTypeFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_17bdae099a0c int64 = 0
var jls_0e15d3f4e162 int64 = 0
var jls_da55d5ad0fe0 int64 = 0
var jls_b1d675682928 int64 = 0
var jls_b8804642b8ad int64 = 0
var jls_29eb552709bf int64 = 0
var jls_7a7e7f1229f1 int64 = 0
var jls_f1153e51b5af int64 = 0
var jls_e56192523424 int64 = 0

