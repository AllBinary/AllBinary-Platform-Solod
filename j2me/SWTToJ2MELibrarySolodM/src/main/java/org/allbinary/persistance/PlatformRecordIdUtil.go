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
// jpackage org.allbinary.persistance

// jclass PlatformRecordIdUtil extends Object
// jfield PlatformRecordIdUtil PLATFORM_SHORT_NAME
var PlatformRecordIdUtil__sinit int64 = 0
var PlatformRecordIdUtil__sv_instance int64 = 0
func PlatformRecordIdUtil__sget_instance() int64 {
    PlatformRecordIdUtil__clinit()
    return PlatformRecordIdUtil__sv_instance
    return 0
}
func PlatformRecordIdUtil__sset_instance(v int64) int64 {
    PlatformRecordIdUtil__clinit()
    PlatformRecordIdUtil__sv_instance = v
    return v
    return 0
}
func PlatformRecordIdUtil__clinit() int64 {
    if (PlatformRecordIdUtil__sinit != 0) {
        return 0
    }
    PlatformRecordIdUtil__sinit = 1
    Object__clinit()
    PlatformRecordIdUtil__sv_instance = PlatformRecordIdUtil__new_0()
    return 0
    return 0
}
func PlatformRecordIdUtil__initFields(this int64) int64 {
    PlatformRecordIdUtil__uset_PLATFORM_SHORT_NAME(this, jr_literal(&jls_c49c0fade498, "AVN"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PlatformRecordIdUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PlatformRecordIdUtil__initFields(this)
    return 0
}
func PlatformRecordIdUtil__new_0() int64 {
    PlatformRecordIdUtil__clinit()
    var this int64 = jnew(jcid_PlatformRecordIdUtil, jsize_PlatformRecordIdUtil)
    _ = this
    PlatformRecordIdUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PlatformRecordIdUtil__s_getInstance_0() int64 {
    PlatformRecordIdUtil__clinit()
        return PlatformRecordIdUtil__sget_instance()
    return 0
    return 0
}
func PlatformRecordIdUtil__m_getRecordId_2__pOS(this int64, p_abeClientInformation int64, p_baseRecordId int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_baseRecordId int64 = p_baseRecordId
    _ = l_baseRecordId
        return jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_toShortString_0(l_abeClientInformation)), jgetf_UNDERSCORE(CommonSeps__s_getInstance_0())), PlatformRecordIdUtil__uget_PLATFORM_SHORT_NAME(this)), l_baseRecordId))
    return 0
    return 0
}
var jls_c49c0fade498 int64 = 0

