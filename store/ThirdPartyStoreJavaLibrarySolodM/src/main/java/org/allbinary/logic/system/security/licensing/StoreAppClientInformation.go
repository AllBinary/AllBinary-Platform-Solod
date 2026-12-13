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

// jclass StoreAppClientInformation extends AbeClientInformation implements LongArrayIdentifierInterface
// jfield StoreAppClientInformation longArrayIdentifier
var StoreAppClientInformation__sinit int64 = 0
func StoreAppClientInformation__clinit() int64 {
    if (StoreAppClientInformation__sinit != 0) {
        return 0
    }
    StoreAppClientInformation__sinit = 1
    AbeClientInformation__clinit()
    return 0
    return 0
}
func StoreAppClientInformation__initFields(this int64) int64 {
    return 0
    return 0
}
func StoreAppClientInformation__init_5(this int64, p_name int64, p_version int64, p_specialName int64, p_shortName int64, p_longArrayIdentifier int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_version int64 = p_version
    _ = l_version
    var l_specialName int64 = p_specialName
    _ = l_specialName
    var l_shortName int64 = p_shortName
    _ = l_shortName
    var l_longArrayIdentifier int64 = p_longArrayIdentifier
    _ = l_longArrayIdentifier
        AbeClientInformation__init_4(this, l_name, l_version, l_specialName, l_shortName)
        if (jexc != 0) {
    return 0
    }
        StoreAppClientInformation__initFields(this)
        StoreAppClientInformation__uset_longArrayIdentifier(this, l_longArrayIdentifier)
    return 0
    return 0
}
func StoreAppClientInformation__new_5(p_name int64, p_version int64, p_specialName int64, p_shortName int64, p_longArrayIdentifier int64) int64 {
    StoreAppClientInformation__clinit()
    var this int64 = jnew(jcid_StoreAppClientInformation, jsize_StoreAppClientInformation)
    _ = this
    StoreAppClientInformation__init_5(this, p_name, p_version, p_specialName, p_shortName, p_longArrayIdentifier)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func StoreAppClientInformation__m_getLongArrayIdentifier_0(this int64) int64 {
        return StoreAppClientInformation__uget_longArrayIdentifier(this)
    return 0
    return 0
}

