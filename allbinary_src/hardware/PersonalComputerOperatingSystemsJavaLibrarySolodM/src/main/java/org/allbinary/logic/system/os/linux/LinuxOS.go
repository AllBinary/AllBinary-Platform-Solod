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
// jpackage org.allbinary.logic.system.os.linux

// jclass LinuxOS extends GenericOperatingSystem
var LinuxOS__sinit int64 = 0
func LinuxOS__clinit() int64 {
    if (LinuxOS__sinit != 0) {
        return 0
    }
    LinuxOS__sinit = 1
    GenericOperatingSystem__clinit()
    return 0
    return 0
}
func LinuxOS__initFields(this int64) int64 {
    return 0
    return 0
}
func LinuxOS__init_0(this int64) int64 {
    GenericOperatingSystem__init_0(this)
    if (jexc != 0) {
        return 0
    }
    LinuxOS__initFields(this)
        LinuxOS__uset_scalable(this, 1)
    return 0
    return 0
}
func LinuxOS__new_0() int64 {
    LinuxOS__clinit()
    var this int64 = jnew(jcid_LinuxOS, jsize_LinuxOS)
    _ = this
    LinuxOS__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LinuxOS__m_isAutoHide_0(this int64) int64 {
        return 1
    return 0
    return 0
}

