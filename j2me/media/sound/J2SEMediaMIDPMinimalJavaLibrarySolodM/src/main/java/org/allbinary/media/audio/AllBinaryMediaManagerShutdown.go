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
// jpackage org.allbinary.media.audio

// jclass AllBinaryMediaManagerShutdown extends Object
var AllBinaryMediaManagerShutdown__sinit int64 = 0
var AllBinaryMediaManagerShutdown__sv_instance int64 = 0
func AllBinaryMediaManagerShutdown__sget_instance() int64 {
    AllBinaryMediaManagerShutdown__clinit()
    return AllBinaryMediaManagerShutdown__sv_instance
    return 0
}
func AllBinaryMediaManagerShutdown__sset_instance(v int64) int64 {
    AllBinaryMediaManagerShutdown__clinit()
    AllBinaryMediaManagerShutdown__sv_instance = v
    return v
    return 0
}
func AllBinaryMediaManagerShutdown__clinit() int64 {
    if (AllBinaryMediaManagerShutdown__sinit != 0) {
        return 0
    }
    AllBinaryMediaManagerShutdown__sinit = 1
    Object__clinit()
    AllBinaryMediaManagerShutdown__sv_instance = AllBinaryMediaManagerShutdown__new_0()
    return 0
    return 0
}
func AllBinaryMediaManagerShutdown__initFields(this int64) int64 {
    return 0
    return 0
}
func AllBinaryMediaManagerShutdown__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AllBinaryMediaManagerShutdown__initFields(this)
    return 0
}
func AllBinaryMediaManagerShutdown__new_0() int64 {
    AllBinaryMediaManagerShutdown__clinit()
    var this int64 = jnew(jcid_AllBinaryMediaManagerShutdown, jsize_AllBinaryMediaManagerShutdown)
    _ = this
    AllBinaryMediaManagerShutdown__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllBinaryMediaManagerShutdown__s_shutdown_1__pO(p_soundsFactoryInterface int64) int64 {
    AllBinaryMediaManagerShutdown__clinit()
    var l_soundsFactoryInterface int64 = p_soundsFactoryInterface
    _ = l_soundsFactoryInterface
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
        jm_putF_3__hSOS__xString_AllBinaryMediaManagerShutdown_String(l_logUtil, jgetf_START(l_commonStrings), AllBinaryMediaManagerShutdown__uget_instance(0), jr_literal(&jls_a23a26c92826, "shutdown"))
        if (jexc != 0) {
    return 0
    }
        AllBinaryMediaManager__s_shutdown_1__hO__xSoundsFactoryInterface(l_soundsFactoryInterface)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_a23a26c92826 int64 = 0

