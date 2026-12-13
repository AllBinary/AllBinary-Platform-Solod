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
// jpackage org.allbinary.logic.system.os

// jclass SystemProperties extends Object
// jfield SystemProperties OS_NAME OS_ARCH OS_VERSION USER_HOME
var SystemProperties__sinit int64 = 0
var SystemProperties__sv_instance int64 = 0
func SystemProperties__sget_instance() int64 {
    SystemProperties__clinit()
    return SystemProperties__sv_instance
    return 0
}
func SystemProperties__sset_instance(v int64) int64 {
    SystemProperties__clinit()
    SystemProperties__sv_instance = v
    return v
    return 0
}
func SystemProperties__clinit() int64 {
    if (SystemProperties__sinit != 0) {
        return 0
    }
    SystemProperties__sinit = 1
    Object__clinit()
    SystemProperties__sv_instance = SystemProperties__new_0()
    return 0
    return 0
}
func SystemProperties__initFields(this int64) int64 {
    SystemProperties__uset_OS_NAME(this, jr_literal(&jls_a8fda3eb79ca, "os.name"))
    if (jexc != 0) {
        return 0
    }
    SystemProperties__uset_OS_ARCH(this, jr_literal(&jls_be01341b18c8, "os.arch"))
    if (jexc != 0) {
        return 0
    }
    SystemProperties__uset_OS_VERSION(this, jr_literal(&jls_dbbef69558fd, "os.version"))
    if (jexc != 0) {
        return 0
    }
    SystemProperties__uset_USER_HOME(this, jr_literal(&jls_07cffe8d6a5b, "user.home"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SystemProperties__s_getInstance_0() int64 {
    SystemProperties__clinit()
        return SystemProperties__sget_instance()
    return 0
    return 0
}
func SystemProperties__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SystemProperties__initFields(this)
    return 0
    return 0
}
func SystemProperties__new_0() int64 {
    SystemProperties__clinit()
    var this int64 = jnew(jcid_SystemProperties, jsize_SystemProperties)
    _ = this
    SystemProperties__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SystemProperties__m_getName_0(this int64) int64 {
        return System__s_getProperty_1__hS(SystemProperties__uget_OS_NAME(this))
    return 0
    return 0
}
func SystemProperties__m_getArch_0(this int64) int64 {
        return System__s_getProperty_1__hS(SystemProperties__uget_OS_ARCH(this))
    return 0
    return 0
}
func SystemProperties__m_getVersion_0(this int64) int64 {
        return System__s_getProperty_1__hS(SystemProperties__uget_OS_VERSION(this))
    return 0
    return 0
}
func SystemProperties__m_getUserHomePath_0(this int64) int64 {
        return System__s_getProperty_1__hS(SystemProperties__uget_USER_HOME(this))
    return 0
    return 0
}
var jls_a8fda3eb79ca int64 = 0
var jls_be01341b18c8 int64 = 0
var jls_dbbef69558fd int64 = 0
var jls_07cffe8d6a5b int64 = 0

