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
// jpackage org.allbinary.logic.system.hardware

// jclass HardwareFactory extends Object
// jfield HardwareFactory SINGLETON
var HardwareFactory__sinit int64 = 0
var HardwareFactory__sv_instance int64 = 0
func HardwareFactory__sget_instance() int64 {
    HardwareFactory__clinit()
    return HardwareFactory__sv_instance
    return 0
}
func HardwareFactory__sset_instance(v int64) int64 {
    HardwareFactory__clinit()
    HardwareFactory__sv_instance = v
    return v
    return 0
}
func HardwareFactory__clinit() int64 {
    if (HardwareFactory__sinit != 0) {
        return 0
    }
    HardwareFactory__sinit = 1
    Object__clinit()
    HardwareFactory__sv_instance = HardwareFactory__new_0()
    return 0
    return 0
}
func HardwareFactory__initFields(this int64) int64 {
    HardwareFactory__uset_SINGLETON(this, NoHardware__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func HardwareFactory__s_getInstance_0() int64 {
    HardwareFactory__clinit()
        return HardwareFactory__sget_instance()
    return 0
    return 0
}
func HardwareFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    HardwareFactory__initFields(this)
    return 0
    return 0
}
func HardwareFactory__new_0() int64 {
    HardwareFactory__clinit()
    var this int64 = jnew(jcid_HardwareFactory, jsize_HardwareFactory)
    _ = this
    HardwareFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HardwareFactory__m_getInstance_1__pO(this int64, p_os int64) int64 {
    var l_os int64 = p_os
    _ = l_os
        for {
            return HardwareFactory__uget_SINGLETON(this)
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jthrow(l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

