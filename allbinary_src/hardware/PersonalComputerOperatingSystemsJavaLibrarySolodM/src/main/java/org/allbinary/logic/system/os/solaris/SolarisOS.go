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
// jpackage org.allbinary.logic.system.os.solaris

// jclass SolarisOS extends GenericOperatingSystem
var SolarisOS__sinit int64 = 0
func SolarisOS__clinit() int64 {
    if (SolarisOS__sinit != 0) {
        return 0
    }
    SolarisOS__sinit = 1
    GenericOperatingSystem__clinit()
    return 0
    return 0
}
func SolarisOS__initFields(this int64) int64 {
    return 0
    return 0
}
func SolarisOS__init_0(this int64) int64 {
    GenericOperatingSystem__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SolarisOS__initFields(this)
        SolarisOS__uset_scalable(this, 1)
    return 0
    return 0
}
func SolarisOS__new_0() int64 {
    SolarisOS__clinit()
    var this int64 = jnew(jcid_SolarisOS, jsize_SolarisOS)
    _ = this
    SolarisOS__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SolarisOS__m_isAutoHide_0(this int64) int64 {
        return 1
    return 0
    return 0
}

