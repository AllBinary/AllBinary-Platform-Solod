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
// jpackage org.allbinary.logic.system.security.licensing

// jclass AbeClientInformationData extends Object
// jfield AbeClientInformationData KEY NAME VERSION SPECIALNAME LICENSEID LICENSE_TYPE PREVIOUSLICENSEID OSNAME OSARCH OSVERSION OS HARDWARE LICENSESERVERS NEWLICENSE ISNEW SPECIAL
var AbeClientInformationData__sinit int64 = 0
var AbeClientInformationData__sv_instance int64 = 0
func AbeClientInformationData__sget_instance() int64 {
    AbeClientInformationData__clinit()
    return AbeClientInformationData__sv_instance
    return 0
}
func AbeClientInformationData__sset_instance(v int64) int64 {
    AbeClientInformationData__clinit()
    AbeClientInformationData__sv_instance = v
    return v
    return 0
}
func AbeClientInformationData__clinit() int64 {
    if (AbeClientInformationData__sinit != 0) {
        return 0
    }
    AbeClientInformationData__sinit = 1
    Object__clinit()
    AbeClientInformationData__sv_instance = AbeClientInformationData__new_0()
    return 0
    return 0
}
func AbeClientInformationData__initFields(this int64) int64 {
    AbeClientInformationData__uset_KEY(this, jr_literal(&jls_64f432a01a4a, "KEY"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_NAME(this, jr_literal(&jls_4c16e96bcf92, "NAME"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_VERSION(this, jr_literal(&jls_1b6caae309e7, "VERSION"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_SPECIALNAME(this, jr_literal(&jls_0c677ee92266, "SPECIALNAME"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_LICENSEID(this, jr_literal(&jls_1e0be1bc2282, "LICENSEID"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_LICENSE_TYPE(this, jr_literal(&jls_f62650ad1f1c, "LICENSETYPE"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_PREVIOUSLICENSEID(this, jr_literal(&jls_72fa4c5b2fdc, "PREVIOUSLICENSEID"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_OSNAME(this, jr_literal(&jls_d514ea4ed687, "OSNAME"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_OSARCH(this, jr_literal(&jls_b3fc6a07859a, "OSARCH"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_OSVERSION(this, jr_literal(&jls_5120fda6928e, "OSVERSION"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_OS(this, jr_literal(&jls_8412936e3467, "OS"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_HARDWARE(this, jr_literal(&jls_67d2d2fbe8de, "HARDWARE"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_LICENSESERVERS(this, jr_literal(&jls_b1a3f627c262, "LICENSESERVERS"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_NEWLICENSE(this, jr_literal(&jls_8be58a44f18f, "NEWLICENSE"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_ISNEW(this, jr_literal(&jls_81f59f6a9ddf, "ISNEW"))
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__uset_SPECIAL(this, jr_literal(&jls_fa868f54ee48, "SPECIAL"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AbeClientInformationData__s_getInstance_0() int64 {
    AbeClientInformationData__clinit()
        return AbeClientInformationData__sget_instance()
    return 0
    return 0
}
func AbeClientInformationData__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    AbeClientInformationData__initFields(this)
    return 0
    return 0
}
func AbeClientInformationData__new_0() int64 {
    AbeClientInformationData__clinit()
    var this int64 = jnew(jcid_AbeClientInformationData, jsize_AbeClientInformationData)
    _ = this
    AbeClientInformationData__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_64f432a01a4a int64 = 0
var jls_4c16e96bcf92 int64 = 0
var jls_1b6caae309e7 int64 = 0
var jls_0c677ee92266 int64 = 0
var jls_1e0be1bc2282 int64 = 0
var jls_f62650ad1f1c int64 = 0
var jls_72fa4c5b2fdc int64 = 0
var jls_d514ea4ed687 int64 = 0
var jls_b3fc6a07859a int64 = 0
var jls_5120fda6928e int64 = 0
var jls_8412936e3467 int64 = 0
var jls_67d2d2fbe8de int64 = 0
var jls_b1a3f627c262 int64 = 0
var jls_8be58a44f18f int64 = 0
var jls_81f59f6a9ddf int64 = 0
var jls_fa868f54ee48 int64 = 0

