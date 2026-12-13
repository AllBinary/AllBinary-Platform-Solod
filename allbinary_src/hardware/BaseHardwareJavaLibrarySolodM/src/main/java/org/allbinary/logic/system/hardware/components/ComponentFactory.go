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
// jpackage org.allbinary.logic.system.hardware.components

// jclass ComponentFactory extends Object
// jfield ComponentFactory VGA IDE SCSI BRIDGE ETHERNET USB MULTIMEDIA PCI RAID SMBUS PIC Class UNKNOWN
var ComponentFactory__sinit int64 = 0
var ComponentFactory__sv_instance int64 = 0
func ComponentFactory__sget_instance() int64 {
    ComponentFactory__clinit()
    return ComponentFactory__sv_instance
    return 0
}
func ComponentFactory__sset_instance(v int64) int64 {
    ComponentFactory__clinit()
    ComponentFactory__sv_instance = v
    return v
    return 0
}
func ComponentFactory__clinit() int64 {
    if (ComponentFactory__sinit != 0) {
        return 0
    }
    ComponentFactory__sinit = 1
    Object__clinit()
    ComponentFactory__sv_instance = ComponentFactory__new_0()
    return 0
    return 0
}
func ComponentFactory__initFields(this int64) int64 {
    ComponentFactory__uset_VGA(this, Component__new_1(jr_literal(&jls_238efdd5a13a, "VGA")))
    if (jexc != 0) {
        return 0
    }
    ComponentFactory__uset_IDE(this, Component__new_1(jr_literal(&jls_7b41c2010f54, "IDE")))
    if (jexc != 0) {
        return 0
    }
    ComponentFactory__uset_SCSI(this, Component__new_1(jr_literal(&jls_31ad09fafc1f, "SCSI")))
    if (jexc != 0) {
        return 0
    }
    ComponentFactory__uset_BRIDGE(this, Component__new_1(jr_literal(&jls_0b8f739a7c78, "bridge")))
    if (jexc != 0) {
        return 0
    }
    ComponentFactory__uset_ETHERNET(this, Component__new_1(jr_literal(&jls_68dcf4ae4d71, "Ethernet")))
    if (jexc != 0) {
        return 0
    }
    ComponentFactory__uset_USB(this, Component__new_1(jr_literal(&jls_eea8954d089f, "USB")))
    if (jexc != 0) {
        return 0
    }
    ComponentFactory__uset_MULTIMEDIA(this, Component__new_1(jr_literal(&jls_a1ddce141a2c, "Multimedia")))
    if (jexc != 0) {
        return 0
    }
    ComponentFactory__uset_PCI(this, Component__new_1(jr_literal(&jls_bc78fe639668, "PCI")))
    if (jexc != 0) {
        return 0
    }
    ComponentFactory__uset_RAID(this, Component__new_1(jr_literal(&jls_e7b345c13ffa, "RAID")))
    if (jexc != 0) {
        return 0
    }
    ComponentFactory__uset_SMBUS(this, Component__new_1(jr_literal(&jls_93f802102982, "SMBus")))
    if (jexc != 0) {
        return 0
    }
    ComponentFactory__uset_PIC(this, Component__new_1(jr_literal(&jls_1d4096a87c2c, "PIC")))
    if (jexc != 0) {
        return 0
    }
    ComponentFactory__uset_Class(this, Component__new_1(jr_literal(&jls_a7361a85cd06, "Class")))
    if (jexc != 0) {
        return 0
    }
    ComponentFactory__uset_UNKNOWN(this, Component__new_1(jgetf_UNKNOWN(CommonStrings__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ComponentFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ComponentFactory__initFields(this)
    return 0
}
func ComponentFactory__new_0() int64 {
    ComponentFactory__clinit()
    var this int64 = jnew(jcid_ComponentFactory, jsize_ComponentFactory)
    _ = this
    ComponentFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ComponentFactory__s_getInstance_0() int64 {
    ComponentFactory__clinit()
        return ComponentFactory__sget_instance()
    return 0
    return 0
}
var jls_238efdd5a13a int64 = 0
var jls_7b41c2010f54 int64 = 0
var jls_31ad09fafc1f int64 = 0
var jls_0b8f739a7c78 int64 = 0
var jls_68dcf4ae4d71 int64 = 0
var jls_eea8954d089f int64 = 0
var jls_a1ddce141a2c int64 = 0
var jls_bc78fe639668 int64 = 0
var jls_e7b345c13ffa int64 = 0
var jls_93f802102982 int64 = 0
var jls_1d4096a87c2c int64 = 0
var jls_a7361a85cd06 int64 = 0

