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
// jpackage org.allbinary.thirdparty.store

// jclass ThirdPartyMessageFactory extends Object
// jfield ThirdPartyMessageFactory AUTHORIZED NOT_AUTHORIZED LINKAGE_ERROR
var ThirdPartyMessageFactory__sinit int64 = 0
var ThirdPartyMessageFactory__sv_instance int64 = 0
func ThirdPartyMessageFactory__sget_instance() int64 {
    ThirdPartyMessageFactory__clinit()
    return ThirdPartyMessageFactory__sv_instance
    return 0
}
func ThirdPartyMessageFactory__sset_instance(v int64) int64 {
    ThirdPartyMessageFactory__clinit()
    ThirdPartyMessageFactory__sv_instance = v
    return v
    return 0
}
func ThirdPartyMessageFactory__clinit() int64 {
    if (ThirdPartyMessageFactory__sinit != 0) {
        return 0
    }
    ThirdPartyMessageFactory__sinit = 1
    Object__clinit()
    ThirdPartyMessageFactory__sv_instance = ThirdPartyMessageFactory__new_0()
    return 0
    return 0
}
func ThirdPartyMessageFactory__initFields(this int64) int64 {
    ThirdPartyMessageFactory__uset_AUTHORIZED(this, jr_literal(&jls_a48d708c0a73, "Authorized"))
    if (jexc != 0) {
        return 0
    }
    ThirdPartyMessageFactory__uset_NOT_AUTHORIZED(this, jr_literal(&jls_e6583581a880, "Not Authorized"))
    if (jexc != 0) {
        return 0
    }
    ThirdPartyMessageFactory__uset_LINKAGE_ERROR(this, jr_literal(&jls_3971191ad2ef, "Linkage Error"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ThirdPartyMessageFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ThirdPartyMessageFactory__initFields(this)
    return 0
}
func ThirdPartyMessageFactory__new_0() int64 {
    ThirdPartyMessageFactory__clinit()
    var this int64 = jnew(jcid_ThirdPartyMessageFactory, jsize_ThirdPartyMessageFactory)
    _ = this
    ThirdPartyMessageFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ThirdPartyMessageFactory__s_getInstance_0() int64 {
    ThirdPartyMessageFactory__clinit()
        return ThirdPartyMessageFactory__sget_instance()
    return 0
    return 0
}
var jls_a48d708c0a73 int64 = 0
var jls_e6583581a880 int64 = 0
var jls_3971191ad2ef int64 = 0

