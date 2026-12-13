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

// jclass ThirdPartyStore extends Object
// jfield ThirdPartyStore authorized name
var ThirdPartyStore__sinit int64 = 0
func ThirdPartyStore__clinit() int64 {
    if (ThirdPartyStore__sinit != 0) {
        return 0
    }
    ThirdPartyStore__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func ThirdPartyStore__initFields(this int64) int64 {
    return 0
    return 0
}
func ThirdPartyStore__init_1(this int64, p_name int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ThirdPartyStore__initFields(this)
        ThirdPartyStore__uset_name(this, l_name)
    return 0
    return 0
}
func ThirdPartyStore__new_1(p_name int64) int64 {
    ThirdPartyStore__clinit()
    var this int64 = jnew(jcid_ThirdPartyStore, jsize_ThirdPartyStore)
    _ = this
    ThirdPartyStore__init_1(this, p_name)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ThirdPartyStore__m_authorize_1__pO(this int64, p_clientInformationInterface int64) int64 {
    var l_clientInformationInterface int64 = p_clientInformationInterface
    _ = l_clientInformationInterface
    return 0
    return 0
}
func ThirdPartyStore__m_isAuthorized_0(this int64) int64 {
        return ThirdPartyStore__uget_authorized(this)
    return 0
    return 0
}
func ThirdPartyStore__m_setAuthorized_1__pZ(this int64, p_authorized int64) int64 {
    var l_authorized int64 = p_authorized
    _ = l_authorized
        ThirdPartyStore__uset_authorized(this, l_authorized)
    return 0
    return 0
}
func ThirdPartyStore__m_getName_0(this int64) int64 {
        return ThirdPartyStore__uget_name(this)
    return 0
    return 0
}

