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
// jpackage org.allbinary.game.midlet

// jclass LicenseLoadingTypeFactory extends Object
// jfield LicenseLoadingTypeFactory INITIAL_LOADING GAME_START LOGIN OTHER
var LicenseLoadingTypeFactory__sinit int64 = 0
var LicenseLoadingTypeFactory__sv_instance int64 = 0
func LicenseLoadingTypeFactory__sget_instance() int64 {
    LicenseLoadingTypeFactory__clinit()
    return LicenseLoadingTypeFactory__sv_instance
    return 0
}
func LicenseLoadingTypeFactory__sset_instance(v int64) int64 {
    LicenseLoadingTypeFactory__clinit()
    LicenseLoadingTypeFactory__sv_instance = v
    return v
    return 0
}
func LicenseLoadingTypeFactory__clinit() int64 {
    if (LicenseLoadingTypeFactory__sinit != 0) {
        return 0
    }
    LicenseLoadingTypeFactory__sinit = 1
    Object__clinit()
    LicenseLoadingTypeFactory__sv_instance = LicenseLoadingTypeFactory__new_0()
    return 0
    return 0
}
func LicenseLoadingTypeFactory__initFields(this int64) int64 {
    LicenseLoadingTypeFactory__uset_INITIAL_LOADING(this, LicenseLoadingType__new_1(jr_literal(&jls_a5618efd83a4, "Initial Loading")))
    if (jexc != 0) {
        return 0
    }
    LicenseLoadingTypeFactory__uset_GAME_START(this, LicenseLoadingType__new_1(jr_literal(&jls_3478ce19b6c6, "Game Start")))
    if (jexc != 0) {
        return 0
    }
    LicenseLoadingTypeFactory__uset_LOGIN(this, LicenseLoadingType__new_1(jr_literal(&jls_6fee144e1a5a, "Login")))
    if (jexc != 0) {
        return 0
    }
    LicenseLoadingTypeFactory__uset_OTHER(this, LicenseLoadingType__new_1(jr_literal(&jls_8577122c034a, "Other/Usually The First Non Demo Level")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LicenseLoadingTypeFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LicenseLoadingTypeFactory__initFields(this)
    return 0
}
func LicenseLoadingTypeFactory__new_0() int64 {
    LicenseLoadingTypeFactory__clinit()
    var this int64 = jnew(jcid_LicenseLoadingTypeFactory, jsize_LicenseLoadingTypeFactory)
    _ = this
    LicenseLoadingTypeFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LicenseLoadingTypeFactory__s_getIntance_0() int64 {
    LicenseLoadingTypeFactory__clinit()
        return LicenseLoadingTypeFactory__sget_instance()
    return 0
    return 0
}
var jls_a5618efd83a4 int64 = 0
var jls_3478ce19b6c6 int64 = 0
var jls_6fee144e1a5a int64 = 0
var jls_8577122c034a int64 = 0

