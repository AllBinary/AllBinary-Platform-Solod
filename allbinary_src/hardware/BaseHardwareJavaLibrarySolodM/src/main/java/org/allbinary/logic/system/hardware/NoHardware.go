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

// jclass NoHardware extends Object implements HardwareInterface
var NoHardware__sinit int64 = 0
var NoHardware__sv_instance int64 = 0
func NoHardware__sget_instance() int64 {
    NoHardware__clinit()
    return NoHardware__sv_instance
    return 0
}
func NoHardware__sset_instance(v int64) int64 {
    NoHardware__clinit()
    NoHardware__sv_instance = v
    return v
    return 0
}
func NoHardware__clinit() int64 {
    if (NoHardware__sinit != 0) {
        return 0
    }
    NoHardware__sinit = 1
    Object__clinit()
    NoHardware__sv_instance = NoHardware__new_0()
    return 0
    return 0
}
func NoHardware__initFields(this int64) int64 {
    return 0
    return 0
}
func NoHardware__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NoHardware__initFields(this)
    return 0
}
func NoHardware__new_0() int64 {
    NoHardware__clinit()
    var this int64 = jnew(jcid_NoHardware, jsize_NoHardware)
    _ = this
    NoHardware__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NoHardware__s_getInstance_0() int64 {
    NoHardware__clinit()
        return NoHardware__sget_instance()
    return 0
    return 0
}
func NoHardware__m_getComponent_1__pI(this int64, p_index int64) int64 {
    var l_index int64 = p_index
    _ = l_index
        return NoHardwareComponent__s_getInstance_0()
    return 0
    return 0
}
func NoHardware__m_toString_0(this int64) int64 {
        return jr_literal(&jls_414b506db3d5, "No Hardware")
    return 0
    return 0
}
func NoHardware__m_compareTo_1__pO(this int64, p_hardwareInterface int64) int64 {
    var l_hardwareInterface int64 = p_hardwareInterface
    _ = l_hardwareInterface
        return 1
    return 0
    return 0
}
func NoHardware__m_difference_1__pO(this int64, p_hardwareInterface int64) int64 {
    var l_hardwareInterface int64 = p_hardwareInterface
    _ = l_hardwareInterface
        return jgetf_NULL_TABLE(StdUtil__s_getInstance_0())
    return 0
    return 0
}
var jls_414b506db3d5 int64 = 0

