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

// jclass SystemHardwareFactory extends Object
// jfield SystemHardwareFactory logUtil commonStrings hardwareInterface
var SystemHardwareFactory__sinit int64 = 0
var SystemHardwareFactory__sv_instance int64 = 0
func SystemHardwareFactory__sget_instance() int64 {
    SystemHardwareFactory__clinit()
    return SystemHardwareFactory__sv_instance
    return 0
}
func SystemHardwareFactory__sset_instance(v int64) int64 {
    SystemHardwareFactory__clinit()
    SystemHardwareFactory__sv_instance = v
    return v
    return 0
}
func SystemHardwareFactory__clinit() int64 {
    if (SystemHardwareFactory__sinit != 0) {
        return 0
    }
    SystemHardwareFactory__sinit = 1
    Object__clinit()
    SystemHardwareFactory__sv_instance = SystemHardwareFactory__new_0()
    return 0
    return 0
}
func SystemHardwareFactory__initFields(this int64) int64 {
    SystemHardwareFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    SystemHardwareFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    SystemHardwareFactory__uset_hardwareInterface(this, NoHardware__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SystemHardwareFactory__s_getInstance_0() int64 {
    SystemHardwareFactory__clinit()
        return SystemHardwareFactory__sget_instance()
    return 0
    return 0
}
func SystemHardwareFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    SystemHardwareFactory__initFields(this)
    return 0
    return 0
}
func SystemHardwareFactory__new_0() int64 {
    SystemHardwareFactory__clinit()
    var this int64 = jnew(jcid_SystemHardwareFactory, jsize_SystemHardwareFactory)
    _ = this
    SystemHardwareFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SystemHardwareFactory__m_getInstance_1__pO(this int64, p_operatingSystemInterface int64) int64 {
    var l_operatingSystemInterface int64 = p_operatingSystemInterface
    _ = l_operatingSystemInterface
        for {
            if jt(jb(SystemHardwareFactory__uget_hardwareInterface(this) == NoHardware__s_getInstance_0())) {
                SystemHardwareFactory__uset_hardwareInterface(this, jm_getInstance_1__hO__xGenericOperatingSystem(HardwareFactory__s_getInstance_0(), l_operatingSystemInterface))
                if (jexc != 0) {
    break
    }
            }
            jm_putF_3__hSOS(SystemHardwareFactory__uget_logUtil(this), jr_literal(&jls_155c55bf613d, "Found Hardware"), this, jgetf_CONSTRUCTOR(SystemHardwareFactory__uget_commonStrings(this)))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(SystemHardwareFactory__uget_logUtil(this), jgetf_EXCEPTION(SystemHardwareFactory__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(SystemHardwareFactory__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
        return SystemHardwareFactory__uget_hardwareInterface(this)
    return 0
    return 0
}
func SystemHardwareFactory__s_static_toString_0() int64 {
    SystemHardwareFactory__clinit()
        var l_systemHardwareFactory int64 = SystemHardwareFactory__s_getInstance_0()
        _ = l_systemHardwareFactory
        if (jexc != 0) {
    return 0
    }
        var l_osBuffer int64 = StringMaker__new_0()
        _ = l_osBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_osBuffer, jr_literal(&jls_2966bcf72713, "Hardware Info: \x0a"))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jgetf_hardwareInterface(l_systemHardwareFactory) != 0)) {
            jm_append_1__hS(l_osBuffer, jm_toString_0(jgetf_hardwareInterface(l_systemHardwareFactory)))
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_append_1__hS(l_osBuffer, jgetf_NULL_STRING(StringUtil__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
        }
        return jm_toString_0(l_osBuffer)
    return 0
    return 0
}
var jls_155c55bf613d int64 = 0
var jls_2966bcf72713 int64 = 0

