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
// jpackage org.allbinary.business.user.role

// jclass BasicUserRoles extends Object
// jfield BasicUserRoles roleVector
var BasicUserRoles__sinit int64 = 0
var BasicUserRoles__sv_instance int64 = 0
func BasicUserRoles__sget_instance() int64 {
    BasicUserRoles__clinit()
    return BasicUserRoles__sv_instance
    return 0
}
func BasicUserRoles__sset_instance(v int64) int64 {
    BasicUserRoles__clinit()
    BasicUserRoles__sv_instance = v
    return v
    return 0
}
func BasicUserRoles__clinit() int64 {
    if (BasicUserRoles__sinit != 0) {
        return 0
    }
    BasicUserRoles__sinit = 1
    Object__clinit()
    BasicUserRoles__sv_instance = BasicUserRoles__new_0()
    return 0
    return 0
}
func BasicUserRoles__initFields(this int64) int64 {
    BasicUserRoles__uset_roleVector(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicUserRoles__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BasicUserRoles__initFields(this)
    return 0
}
func BasicUserRoles__new_0() int64 {
    BasicUserRoles__clinit()
    var this int64 = jnew(jcid_BasicUserRoles, jsize_BasicUserRoles)
    _ = this
    BasicUserRoles__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicUserRoles__s_getInstance_0() int64 {
    BasicUserRoles__clinit()
        return BasicUserRoles__sget_instance()
    return 0
    return 0
}
func BasicUserRoles__m_getRole_1__pS(this int64, p_role int64) int64 {
    var l_role int64 = p_role
    _ = l_role
        var l_roleVector int64 = jm_getAll_0(this)
        _ = l_roleVector
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(l_roleVector)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66691 bool = true
_ = jfirst_N66691
            for {
                if (!jfirst_N66691) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66691 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_userRole int64 = jm_get_1__hI(l_roleVector, l_index)
            _ = l_userRole
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_compareTo_1__hS(l_role, jm_toString_0(l_userRole)) == 0)) {
                return l_userRole
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jthrow(Exception__new_1(jr_literal(&jls_b06b4cc1ed6c, "Unable to get role - Unknown Role")))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicUserRoles__m_getAll_0(this int64) int64 {
        return BasicUserRoles__uget_roleVector(this)
    return 0
    return 0
}
var jls_b06b4cc1ed6c int64 = 0

