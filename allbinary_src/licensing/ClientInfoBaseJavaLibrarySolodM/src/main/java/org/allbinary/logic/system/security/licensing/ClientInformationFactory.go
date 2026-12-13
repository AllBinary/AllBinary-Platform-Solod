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
// jpackage org.allbinary.logic.system.security.licensing

// jclass ClientInformationFactory extends Object
var ClientInformationFactory__sinit int64 = 0
func ClientInformationFactory__clinit() int64 {
    if (ClientInformationFactory__sinit != 0) {
        return 0
    }
    ClientInformationFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func ClientInformationFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func ClientInformationFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ClientInformationFactory__initFields(this)
    return 0
}
func ClientInformationFactory__new_0() int64 {
    ClientInformationFactory__clinit()
    var this int64 = jnew(jcid_ClientInformationFactory, jsize_ClientInformationFactory)
    _ = this
    ClientInformationFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ClientInformationFactory__m_getInstance_0(this int64) int64 {
        var l_logUtil int64 = LogUtil__s_getInstance_0()
        _ = l_logUtil
        if (jexc != 0) {
    return 0
    }
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(l_logUtil, jgetf_NOT_IMPLEMENTED(l_commonStrings), this, jgetf_GET_INSTANCE(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        var l_stringUtil int64 = StringUtil__s_getInstance_0()
        _ = l_stringUtil
        if (jexc != 0) {
    return 0
    }
        return ClientInformation__new_4(jgetf_NULL_STRING(l_stringUtil), jgetf_NULL_STRING(l_stringUtil), jgetf_NULL_STRING(l_stringUtil), jgetf_NULL_STRING(l_stringUtil))
    return 0
    return 0
}

